from __future__ import annotations

import unittest
from dataclasses import dataclass
from datetime import UTC, datetime

from agentq.models import (
    RemoteItem,
    TaskRecord,
    fingerprint_remote_fields,
    merge_push_flags,
)
from agentq.service import AgentQService


def make_issue(
    uid: str,
    provider: str,
    remote_key: str,
    local_project: str,
    status: str,
    title: str = "Issue",
) -> RemoteItem:
    return RemoteItem(
        uid=uid,
        provider=provider,
        remote_key=remote_key,
        local_project=local_project,
        title=title,
        url=f"https://example.com/{remote_key}",
        remote_status=status,
        updated_at=datetime(2026, 3, 18, tzinfo=UTC),
        fingerprint=fingerprint_remote_fields(
            {"title": title, "remote_status": status}
        ),
        labels=(),
        assignee=None,
        project_name=None,
        cycle_name=None,
        milestone_name=None,
    )


def make_task(
    uid: str, remote_key: str, push_flags: str = "", status: str = "pending"
) -> TaskRecord:
    return TaskRecord(
        raw={
            "uuid": f"uuid-{uid}",
            "status": status,
            "description": "Issue",
            "agentq_uid": uid,
            "agentq_remote_key": remote_key,
            "agentq_push_flags": push_flags,
        }
    )


def make_draft_task(ref_id: int = 1, status: str = "pending") -> TaskRecord:
    return TaskRecord(
        raw={
            "id": ref_id,
            "uuid": f"uuid-draft-{ref_id}",
            "status": status,
            "description": "Draft task",
            "agentq_mode": "draft",
            "agentq_provider": "github",
            "agentq_exec_state": "queued",
            "agentq_push_flags": "",
        }
    )


@dataclass
class FakeGitHubClient:
    provider: str
    issues: list[RemoteItem]
    calls: list[str]

    def list_items(self) -> list[RemoteItem]:
        return list(self.issues)

    def create_from_draft(self, task: TaskRecord) -> RemoteItem:
        self.calls.append(f"create:{task.description}")
        return make_issue(
            "github:owner/repo#9",
            self.provider,
            "owner/repo#9",
            "repo",
            "ready",
            title=task.description,
        )

    def transition_active(self, task: TaskRecord) -> None:
        self.calls.append(f"active:{task.uid}")

    def transition_blocked(self, task: TaskRecord) -> None:
        self.calls.append(f"blocked:{task.uid}")

    def ensure_pr_comment(self, task: TaskRecord) -> bool:
        self.calls.append(f"pr:{task.uid}")
        return True

    def ensure_closed(self, task: TaskRecord) -> bool:
        self.calls.append(f"done:{task.uid}")
        return True


@dataclass
class FakeStore:
    tasks: dict[str, TaskRecord]
    created: list[str]
    updated: list[str]
    completed: list[str]
    cleared: list[str]
    errors: list[str]

    def list_agentq_tasks(self) -> list[TaskRecord]:
        return list(self.tasks.values())

    def create_from_remote(self, issue: RemoteItem) -> TaskRecord:
        task = make_task(issue.uid, issue.remote_key)
        task.raw["agentq_mode"] = "tracked"
        task.raw["agentq_provider"] = issue.provider
        task.raw["agentq_milestone"] = issue.milestone_name or ""
        self.tasks[issue.uid] = task
        self.created.append(issue.uid)
        return task

    def update_remote_fields(self, task: TaskRecord, issue: RemoteItem) -> TaskRecord:
        task.raw["agentq_mode"] = "tracked"
        task.raw["agentq_remote_status"] = issue.remote_status
        task.raw["agentq_milestone"] = issue.milestone_name or ""
        self.updated.append(issue.uid)
        return task

    def complete_upstream_closed(self, uid: str) -> TaskRecord:
        task = self.tasks[uid]
        task.raw["status"] = "completed"
        self.completed.append(uid)
        return task

    def set_started(self, ref: str, agent_id: str) -> TaskRecord:
        task = self.require_ref(ref)
        task.raw["agentq_agent_id"] = agent_id
        task.raw["agentq_exec_state"] = "active"
        if task.mode != "draft":
            task.raw["agentq_push_flags"] = merge_push_flags(
                task.raw.get("agentq_push_flags"), "start"
            )
        return task

    def set_blocked(self, ref: str, reason: str) -> TaskRecord:
        task = self.require_ref(ref)
        task.raw["agentq_block_reason"] = reason
        task.raw["agentq_exec_state"] = "blocked"
        if task.mode != "draft":
            task.raw["agentq_push_flags"] = merge_push_flags(
                task.raw.get("agentq_push_flags"), "block"
            )
        return task

    def set_pr(self, ref: str, url: str) -> TaskRecord:
        task = self.require_ref(ref)
        task.raw["agentq_pr_url"] = url
        if task.mode != "draft":
            task.raw["agentq_push_flags"] = merge_push_flags(
                task.raw.get("agentq_push_flags"), "pr"
            )
        return task

    def set_done(self, ref: str) -> TaskRecord:
        task = self.require_ref(ref)
        task.raw["status"] = "completed"
        task.raw["agentq_exec_state"] = "done"
        if task.mode != "draft":
            task.raw["agentq_push_flags"] = merge_push_flags(
                task.raw.get("agentq_push_flags"), "done"
            )
        return task

    def clear_push_state(
        self, uid: str, remote_status: str | None = None
    ) -> TaskRecord:
        task = self.tasks[uid]
        task.raw["agentq_push_flags"] = ""
        if remote_status is not None:
            task.raw["agentq_remote_status"] = remote_status
        self.cleared.append(uid)
        return task

    def set_last_error(self, uid: str, message: str) -> TaskRecord:
        task = self.tasks[uid]
        task.raw["agentq_last_error"] = message
        self.errors.append(uid)
        return task

    def get_by_ref(self, ref: str) -> TaskRecord | None:
        if ref in self.tasks:
            return self.tasks[ref]
        for task in self.tasks.values():
            if task.raw.get("uuid") == ref or str(task.raw.get("id", "")) == ref:
                return task
        return None

    def require_ref(self, ref: str) -> TaskRecord:
        task = self.get_by_ref(ref)
        if task is None:
            raise RuntimeError(f"Task not found: {ref}")
        return task

    def promote_draft(self, ref: str, issue: RemoteItem) -> TaskRecord:
        task = self.require_ref(ref)
        task.raw["agentq_mode"] = "tracked"
        task.raw["agentq_uid"] = issue.uid
        task.raw["agentq_provider"] = issue.provider
        task.raw["agentq_remote_key"] = issue.remote_key
        task.raw["agentq_remote_status"] = issue.remote_status
        push_flags = str(task.raw.get("agentq_push_flags", ""))
        if task.raw.get("agentq_exec_state") == "active":
            push_flags = merge_push_flags(push_flags, "start")
        elif task.raw.get("agentq_exec_state") == "blocked":
            push_flags = merge_push_flags(push_flags, "block")
        elif (
            task.raw.get("agentq_exec_state") == "done"
            or task.raw.get("status") == "completed"
        ):
            push_flags = merge_push_flags(push_flags, "done")
        if task.raw.get("agentq_pr_url"):
            push_flags = merge_push_flags(push_flags, "pr")
        task.raw["agentq_push_flags"] = push_flags
        self.tasks[issue.uid] = task
        return task

    def doctor(self) -> list[str]:
        return []

    def list_rows(self) -> list[dict[str, str]]:
        return []


class ServiceTests(unittest.TestCase):
    def test_sync_pull_creates_open_issues_and_skips_closed_missing_tasks(self) -> None:
        github = FakeGitHubClient(
            provider="github",
            issues=[
                make_issue(
                    "github:owner/repo#1",
                    "github",
                    "owner/repo#1",
                    "repo",
                    "ready",
                    title="Open issue",
                ),
                make_issue(
                    "github:owner/repo#2",
                    "github",
                    "owner/repo#2",
                    "repo",
                    "done",
                    title="Closed issue",
                ),
            ],
            calls=[],
        )
        store = FakeStore(
            tasks={}, created=[], updated=[], completed=[], cleared=[], errors=[]
        )
        service = AgentQService(planner=github, store=store)

        result = service.sync_pull()

        self.assertEqual(result.created, 1)
        self.assertEqual(result.skipped_closed, 1)
        self.assertIn("github:owner/repo#1", store.tasks)
        self.assertNotIn("github:owner/repo#2", store.tasks)

    def test_sync_pull_completes_existing_task_when_remote_closed(self) -> None:
        issue = make_issue(
            "github:owner/repo#1", "github", "owner/repo#1", "repo", "done"
        )
        task = make_task(issue.uid, issue.remote_key)
        github = FakeGitHubClient(provider="github", issues=[issue], calls=[])
        store = FakeStore(
            tasks={issue.uid: task},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )
        service = AgentQService(planner=github, store=store)

        result = service.sync_pull()

        self.assertEqual(result.updated, 1)
        self.assertEqual(result.completed, 1)
        self.assertEqual(task.raw["status"], "completed")

    def test_local_commands_mark_push_flags(self) -> None:
        issue = make_issue(
            "github:owner/repo#1", "github", "owner/repo#1", "repo", "ready"
        )
        task = make_task(issue.uid, issue.remote_key)
        github = FakeGitHubClient(provider="github", issues=[], calls=[])
        store = FakeStore(
            tasks={issue.uid: task},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )
        service = AgentQService(planner=github, store=store)

        service.start(issue.uid, "agent-1")
        service.pr(issue.uid, "https://github.com/owner/repo/pull/10")
        service.done(issue.uid)

        self.assertEqual(task.raw["agentq_push_flags"], "start,pr,done")
        self.assertEqual(task.raw["status"], "completed")

    def test_sync_push_orders_operations_and_clears_flags(self) -> None:
        issue = make_issue(
            "github:owner/repo#1", "github", "owner/repo#1", "repo", "ready"
        )
        task = make_task(issue.uid, issue.remote_key, push_flags="start,pr,done")
        task.raw["agentq_pr_url"] = "https://github.com/owner/repo/pull/10"
        github = FakeGitHubClient(provider="github", issues=[], calls=[])
        store = FakeStore(
            tasks={issue.uid: task},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )
        service = AgentQService(planner=github, store=store)

        result = service.sync_push()

        self.assertEqual(result.pushed, 1)
        self.assertEqual(
            github.calls,
            [
                "active:github:owner/repo#1",
                "pr:github:owner/repo#1",
                "done:github:owner/repo#1",
            ],
        )
        self.assertEqual(task.raw["agentq_push_flags"], "")
        self.assertEqual(task.raw["agentq_remote_status"], "done")

    def test_sync_pull_accepts_linear_items(self) -> None:
        issue = make_issue("linear:ENG-12", "linear", "ENG-12", "ENG", "active")
        planner = FakeGitHubClient(provider="linear", issues=[issue], calls=[])
        store = FakeStore(
            tasks={},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )
        service = AgentQService(planner=planner, store=store)

        result = service.sync_pull()

        self.assertEqual(result.created, 1)
        self.assertEqual(store.tasks["linear:ENG-12"].raw["agentq_provider"], "linear")

    def test_sync_pull_preserves_milestone_metadata(self) -> None:
        issue = make_issue("linear:WIZ-26", "linear", "WIZ-26", "Wizerd", "ready")
        issue = RemoteItem(
            uid=issue.uid,
            provider=issue.provider,
            remote_key=issue.remote_key,
            local_project=issue.local_project,
            title=issue.title,
            url=issue.url,
            remote_status=issue.remote_status,
            updated_at=issue.updated_at,
            fingerprint=issue.fingerprint,
            labels=issue.labels,
            assignee=issue.assignee,
            project_name=issue.project_name,
            cycle_name=issue.cycle_name,
            milestone_name="Wizerd",
        )
        planner = FakeGitHubClient(provider="linear", issues=[issue], calls=[])
        store = FakeStore(
            tasks={},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )
        service = AgentQService(planner=planner, store=store)

        service.sync_pull()

        self.assertEqual(store.tasks["linear:WIZ-26"].raw["agentq_milestone"], "Wizerd")

    def test_doctor_ignores_draft_tasks_missing_remote_identity(self) -> None:
        draft = TaskRecord(
            raw={
                "uuid": "uuid-draft",
                "status": "pending",
                "description": "Draft task",
                "agentq_mode": "draft",
                "agentq_provider": "github",
            }
        )
        store = FakeStore(
            tasks={"draft": draft},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )

        self.assertEqual(store.doctor(), [])

    def test_publish_promotes_draft_task(self) -> None:
        draft = make_draft_task()
        draft.raw["description"] = "Publish draft"
        planner = FakeGitHubClient(provider="github", issues=[], calls=[])
        store = FakeStore(
            tasks={"1": draft},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )
        service = AgentQService(planner=planner, store=store)

        result = service.publish("1")

        self.assertEqual(planner.calls, ["create:Publish draft"])
        self.assertEqual(result.raw["agentq_mode"], "tracked")
        self.assertEqual(result.raw["agentq_uid"], "github:owner/repo#9")

    def test_draft_tasks_can_start_locally_without_push_flags(self) -> None:
        draft = make_draft_task()
        planner = FakeGitHubClient(provider="github", issues=[], calls=[])
        store = FakeStore(
            tasks={"1": draft},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )
        service = AgentQService(planner=planner, store=store)

        result = service.start("1", "agent-1")

        self.assertEqual(result.raw["agentq_exec_state"], "active")
        self.assertEqual(result.raw["agentq_agent_id"], "agent-1")
        self.assertEqual(result.raw["agentq_push_flags"], "")
        self.assertEqual(planner.calls, [])

    def test_publish_carries_local_draft_state_into_pending_push_flags(self) -> None:
        draft = make_draft_task()
        draft.raw["description"] = "Publish active draft"
        draft.raw["agentq_exec_state"] = "active"
        draft.raw["agentq_pr_url"] = "https://github.com/owner/repo/pull/10"
        planner = FakeGitHubClient(provider="github", issues=[], calls=[])
        store = FakeStore(
            tasks={"1": draft},
            created=[],
            updated=[],
            completed=[],
            cleared=[],
            errors=[],
        )
        service = AgentQService(planner=planner, store=store)

        result = service.publish("1")

        self.assertEqual(result.raw["agentq_mode"], "tracked")
        self.assertEqual(result.raw["agentq_push_flags"], "start,pr")


if __name__ == "__main__":
    unittest.main()
