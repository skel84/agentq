from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path

from agentq.documents import init_doc_file
from agentq.models import (
    PUSH_FLAG_BLOCK,
    PUSH_FLAG_DONE,
    PUSH_FLAG_ORDER,
    PUSH_FLAG_PR,
    PUSH_FLAG_START,
    TaskRecord,
)
from agentq.planner import PlannerClient
from agentq.task_graph import write_task_graph_markdown
from agentq.taskstore import TaskwarriorStore


@dataclass
class PullResult:
    created: int = 0
    updated: int = 0
    completed: int = 0
    skipped_closed: int = 0


@dataclass
class PushResult:
    pushed: int = 0
    failed: int = 0


@dataclass
class AgentQService:
    planner: PlannerClient
    store: TaskwarriorStore

    def sync_pull(self) -> PullResult:
        result = PullResult()
        local_by_uid = {
            task.uid: task for task in self.store.list_agentq_tasks() if task.uid
        }
        for item in self.planner.list_items():
            current = local_by_uid.get(item.uid)
            if current is None:
                if item.remote_status in {"done", "canceled"}:
                    result.skipped_closed += 1
                    continue
                self.store.create_from_remote(item)
                result.created += 1
                continue

            self.store.update_remote_fields(current, item)
            result.updated += 1
            if (
                item.remote_status in {"done", "canceled"}
                and current.status != "completed"
            ):
                self.store.complete_upstream_closed(item.uid)
                result.completed += 1
        return result

    def start(self, ref: str, agent_id: str) -> TaskRecord:
        return self.store.set_started(ref, agent_id)

    def publish(self, ref: str) -> TaskRecord:
        task = self.store.require_ref(ref)
        if task.mode != "draft":
            raise ValueError(f"Task {ref} is not a draft task")
        item = self.planner.create_from_draft(task)
        return self.store.promote_draft(ref, item)

    def init_doc(self, ref: str, force: bool = False) -> Path:
        task = self.store.require_ref(ref)
        repo_root = Path(self.store.config.workdir or ".").resolve()
        return init_doc_file(task, repo_root=repo_root, force=force)

    def graph_tasks(
        self, output_path: str | None = None, include_completed: bool = False
    ) -> Path:
        repo_root = Path(self.store.config.workdir or ".").resolve()
        return write_task_graph_markdown(
            self.store.list_agentq_tasks(),
            repo_root=repo_root,
            output_path=output_path,
            include_completed=include_completed,
        )

    def block(self, ref: str, reason: str) -> TaskRecord:
        return self.store.set_blocked(ref, reason)

    def pr(self, ref: str, url: str) -> TaskRecord:
        return self.store.set_pr(ref, url)

    def done(self, ref: str) -> TaskRecord:
        return self.store.set_done(ref)

    def sync_push(self) -> PushResult:
        result = PushResult()
        for task in self.store.list_agentq_tasks():
            if not task.push_flags:
                continue
            try:
                remote_status: str | None = None
                for flag in PUSH_FLAG_ORDER:
                    if flag not in task.push_flags:
                        continue
                    if flag == PUSH_FLAG_START:
                        self.planner.transition_active(task)
                        remote_status = "active"
                    elif flag == PUSH_FLAG_BLOCK:
                        self.planner.transition_blocked(task)
                        remote_status = "blocked"
                    elif flag == PUSH_FLAG_PR:
                        self.planner.ensure_pr_comment(task)
                    elif flag == PUSH_FLAG_DONE:
                        self.planner.ensure_closed(task)
                        remote_status = "done"
                self.store.clear_push_state(task.uid, remote_status=remote_status)
                result.pushed += 1
            except Exception as exc:
                self.store.set_last_error(task.uid, str(exc))
                result.failed += 1
        return result

    def doctor(self) -> list[str]:
        return self.store.doctor()
