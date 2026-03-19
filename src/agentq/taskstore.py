from __future__ import annotations

import json
import subprocess
from dataclasses import dataclass
from datetime import UTC, datetime
from typing import Any

from agentq.config import TaskwarriorConfig
from agentq.models import (
    RemoteItem,
    TaskRecord,
    format_taskwarrior_datetime,
    merge_push_flags,
)


class TaskStoreError(RuntimeError):
    pass


@dataclass
class TaskwarriorStore:
    config: TaskwarriorConfig

    def _base_command(self) -> list[str]:
        return [*self.config.command, *self.config.extra_args]

    def _run(self, *args: str) -> str:
        result = subprocess.run(
            [*self._base_command(), *args],
            check=False,
            capture_output=True,
            text=True,
            cwd=self.config.workdir or None,
        )
        if result.returncode != 0:
            message = result.stderr.strip() or result.stdout.strip()
            if "No Taskfile found" in message:
                raise TaskStoreError(
                    "Configured task command is not Taskwarrior. Set [taskwarrior].command "
                    'to the real Taskwarrior binary, for example an absolute path, or ["task"] '
                    "only if that name is not already claimed by another tool."
                )
            raise TaskStoreError(message)
        return result.stdout

    def _load_agentq_tasks(self) -> list[TaskRecord]:
        output = self._run("status.any:", f"+{self.config.agent_tag}", "export")
        payload = json.loads(output)
        return [
            TaskRecord(raw=item)
            for item in payload
            if str(item.get("status", "")).strip() != "deleted"
        ]

    def _build_local_ref(self, task: TaskRecord) -> str:
        if task.id not in (None, "0"):
            return str(task.id)
        return task.uuid.split("-", 1)[0]

    def _backfill_local_refs(self, tasks: list[TaskRecord]) -> bool:
        updated = False
        for task in tasks:
            if task.uid or task.local_ref:
                continue
            local_ref = self._build_local_ref(task)
            self._run(task.uuid, "modify", f"agentq_local_ref:{local_ref}")
            updated = True
        return updated

    def list_agentq_tasks(self) -> list[TaskRecord]:
        tasks = self._load_agentq_tasks()
        if self._backfill_local_refs(tasks):
            tasks = self._load_agentq_tasks()
        return tasks

    def get_by_uid(self, uid: str) -> TaskRecord | None:
        for task in self.list_agentq_tasks():
            if task.uid == uid:
                return task
        return None

    def get_by_ref(self, ref: str) -> TaskRecord | None:
        normalized = ref.strip()
        for task in self.list_agentq_tasks():
            if task.uid == normalized:
                return task
            if task.local_ref == normalized:
                return task
            if task.uuid == normalized:
                return task
            if task.id == normalized:
                return task
        return None

    def create_from_remote(self, item: RemoteItem) -> TaskRecord:
        args = [
            "add",
            f"project:{item.local_project}",
            f"+{self.config.agent_tag}",
            f"+{item.provider}",
            "agentq_mode:tracked",
            f"agentq_uid:{item.uid}",
            f"agentq_provider:{item.provider}",
            f"agentq_remote_key:{item.remote_key}",
            f"agentq_remote_url:{item.url}",
            f"agentq_remote_status:{item.remote_status}",
            f"agentq_remote_updated:{format_taskwarrior_datetime(item.updated_at)}",
            f"agentq_fingerprint:{item.fingerprint}",
            "agentq_exec_state:queued",
        ]
        if item.milestone_name:
            args.append(f"agentq_milestone:{item.milestone_name}")
        args.extend(["--", item.title])
        self._run(*args)
        task = self.get_by_uid(item.uid)
        if task is None:
            raise TaskStoreError(
                f"Created task for {item.uid}, but could not reload it"
            )
        return task

    def update_remote_fields(self, task: TaskRecord, item: RemoteItem) -> TaskRecord:
        args = [
            task.uuid,
            "modify",
            f"description:{item.title}",
            f"project:{item.local_project}",
            "agentq_mode:tracked",
            f"agentq_provider:{item.provider}",
            f"agentq_remote_key:{item.remote_key}",
            f"agentq_remote_url:{item.url}",
            f"agentq_remote_status:{item.remote_status}",
            f"agentq_remote_updated:{format_taskwarrior_datetime(item.updated_at)}",
            f"agentq_fingerprint:{item.fingerprint}",
            f"agentq_milestone:{item.milestone_name or ''}",
        ]
        self._run(*args)
        updated = self.get_by_uid(item.uid)
        if updated is None:
            raise TaskStoreError(f"Task disappeared after update: {item.uid}")
        return updated

    def annotate(self, uid: str, text: str) -> None:
        task = self.require(uid)
        self._run(task.uuid, "annotate", text)

    def require(self, uid: str) -> TaskRecord:
        task = self.get_by_uid(uid)
        if task is None:
            raise TaskStoreError(f"Task not found: {uid}")
        return task

    def require_ref(self, ref: str) -> TaskRecord:
        task = self.get_by_ref(ref)
        if task is None:
            raise TaskStoreError(f"Task not found: {ref}")
        return task

    def _reload_task(self, task: TaskRecord) -> TaskRecord:
        return self.require_ref(task.uid or task.uuid)

    def _merge_push_flags_for_task(self, task: TaskRecord, *flags: str) -> str:
        if task.mode == "draft" or not task.uid:
            return str(task.raw.get("agentq_push_flags", ""))
        return merge_push_flags(task.raw.get("agentq_push_flags"), *flags)

    def _publish_push_flags(self, task: TaskRecord) -> str:
        push_flags = str(task.raw.get("agentq_push_flags", ""))
        exec_state = str(task.raw.get("agentq_exec_state", "")).strip()
        if exec_state == "active":
            push_flags = merge_push_flags(push_flags, "start")
        elif exec_state == "blocked":
            push_flags = merge_push_flags(push_flags, "block")
        elif exec_state == "done" or task.status == "completed":
            push_flags = merge_push_flags(push_flags, "done")
        if task.pr_url:
            push_flags = merge_push_flags(push_flags, "pr")
        return push_flags

    def set_started(self, ref: str, agent_id: str) -> TaskRecord:
        task = self.require_ref(ref)
        push_flags = self._merge_push_flags_for_task(task, "start")
        self._run(
            task.uuid,
            "modify",
            "start:now",
            "agentq_exec_state:active",
            f"agentq_agent_id:{agent_id}",
            f"agentq_push_flags:{push_flags}",
        )
        return self._reload_task(task)

    def set_blocked(self, ref: str, reason: str) -> TaskRecord:
        task = self.require_ref(ref)
        push_flags = self._merge_push_flags_for_task(task, "block")
        self._run(
            task.uuid,
            "modify",
            "agentq_exec_state:blocked",
            f"agentq_block_reason:{reason}",
            f"agentq_push_flags:{push_flags}",
        )
        self._run(task.uuid, "annotate", reason)
        return self._reload_task(task)

    def set_pr(self, ref: str, url: str) -> TaskRecord:
        task = self.require_ref(ref)
        push_flags = self._merge_push_flags_for_task(task, "pr")
        self._run(
            task.uuid,
            "modify",
            f"agentq_pr_url:{url}",
            f"agentq_push_flags:{push_flags}",
        )
        return self._reload_task(task)

    def set_done(self, ref: str) -> TaskRecord:
        task = self.require_ref(ref)
        push_flags = self._merge_push_flags_for_task(task, "done")
        self._run(
            task.uuid,
            "modify",
            "agentq_exec_state:done",
            f"agentq_push_flags:{push_flags}",
        )
        self._run(task.uuid, "done")
        return self._reload_task(task)

    def complete_upstream_closed(self, uid: str) -> TaskRecord:
        task = self.require(uid)
        if task.status == "completed":
            return task
        self._run(task.uuid, "modify", "agentq_exec_state:done")
        self._run(task.uuid, "done")
        self._run(task.uuid, "annotate", "Closed upstream")
        return self.require(uid)

    def clear_push_state(
        self, uid: str, remote_status: str | None = None
    ) -> TaskRecord:
        task = self.require(uid)
        args = [
            task.uuid,
            "modify",
            "agentq_push_flags:",
            f"agentq_last_pushed:{format_taskwarrior_datetime(datetime.now(tz=UTC))}",
            "agentq_last_error:",
        ]
        if remote_status is not None:
            args.append(f"agentq_remote_status:{remote_status}")
        self._run(*args)
        return self.require(uid)

    def set_last_error(self, uid: str, message: str) -> TaskRecord:
        task = self.require(uid)
        self._run(task.uuid, "modify", f"agentq_last_error:{message}")
        return self.require(uid)

    def promote_draft(self, ref: str, item: RemoteItem) -> TaskRecord:
        task = self.require_ref(ref)
        push_flags = self._publish_push_flags(task)
        args = [
            task.uuid,
            "modify",
            "agentq_mode:tracked",
            f"agentq_uid:{item.uid}",
            f"agentq_provider:{item.provider}",
            f"agentq_remote_key:{item.remote_key}",
            f"agentq_remote_url:{item.url}",
            f"agentq_remote_status:{item.remote_status}",
            f"agentq_remote_updated:{format_taskwarrior_datetime(item.updated_at)}",
            f"agentq_fingerprint:{item.fingerprint}",
            f"agentq_milestone:{item.milestone_name or ''}",
            f"agentq_push_flags:{push_flags}",
        ]
        self._run(*args)
        updated = self.get_by_uid(item.uid)
        if updated is None:
            raise TaskStoreError(
                f"Draft was published but could not reload task: {item.uid}"
            )
        return updated

    def doctor(self) -> list[str]:
        issues: list[str] = []
        seen: dict[str, str] = {}
        for task in self.list_agentq_tasks():
            if task.mode == "draft":
                continue

            if not task.uid:
                issues.append(f"{task.uuid}: missing agentq_uid")
            elif task.uid in seen:
                issues.append(
                    f"{task.uuid}: duplicate uid {task.uid} also on {seen[task.uid]}"
                )
            else:
                seen[task.uid] = task.uuid

            if not task.remote_key:
                issues.append(f"{task.uuid}: missing agentq_remote_key")

            invalid = [
                flag
                for flag in task.push_flags
                if flag not in {"start", "block", "pr", "done"}
            ]
            if invalid:
                issues.append(f"{task.uuid}: invalid push flags {','.join(invalid)}")

            last_error = str(task.raw.get("agentq_last_error", "")).strip()
            if last_error:
                issues.append(f"{task.uuid}: last push error: {last_error}")
        return issues

    def list_rows(self) -> list[dict[str, Any]]:
        rows: list[dict[str, Any]] = []
        for task in self.list_agentq_tasks():
            rows.append(
                {
                    "ref": task.ref,
                    "uuid": task.uuid,
                    "project": task.project or "",
                    "provider": task.provider,
                    "mode": task.mode,
                    "status": task.status,
                    "exec_state": str(task.raw.get("agentq_exec_state", "")),
                    "milestone": task.milestone or "",
                    "doc_status": task.doc_status or "",
                    "doc_path": task.doc_path or "",
                    "description": task.description,
                    "dirty": ",".join(task.push_flags),
                }
            )
        return rows
