from __future__ import annotations

from typing import Protocol

from agentq.models import RemoteItem, TaskRecord


class PlannerClient(Protocol):
    provider: str

    def list_items(self) -> list[RemoteItem]: ...

    def create_from_draft(self, task: TaskRecord) -> RemoteItem: ...

    def transition_active(self, task: TaskRecord) -> None: ...

    def transition_blocked(self, task: TaskRecord) -> None: ...

    def ensure_pr_comment(self, task: TaskRecord) -> bool: ...

    def ensure_closed(self, task: TaskRecord) -> bool: ...
