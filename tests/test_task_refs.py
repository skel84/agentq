from __future__ import annotations

import json
import unittest

from agentq.config import TaskwarriorConfig
from agentq.models import TaskRecord
from agentq.taskstore import TaskwarriorStore


class HealingStore(TaskwarriorStore):
    def __init__(self, tasks: list[TaskRecord]) -> None:
        super().__init__(
            config=TaskwarriorConfig(
                command=("task",), extra_args=(), agent_tag="agentq", workdir=None
            )
        )
        self.tasks = tasks
        self.modified: list[tuple[str, str]] = []

    def _run(self, *args: str) -> str:
        if args == ("status.any:", "+agentq", "export"):
            return json.dumps([task.raw for task in self.tasks])
        if (
            len(args) == 3
            and args[1] == "modify"
            and args[2].startswith("agentq_local_ref:")
        ):
            uuid = args[0]
            value = args[2].split(":", 1)[1]
            for task in self.tasks:
                if task.uuid == uuid:
                    task.raw["agentq_local_ref"] = value
                    self.modified.append((uuid, value))
                    return ""
        raise AssertionError(f"Unexpected command: {args}")


class TaskRefTests(unittest.TestCase):
    def test_ref_prefers_local_ref_for_completed_drafts(self) -> None:
        task = TaskRecord(
            raw={
                "id": 0,
                "uuid": "deadbeef-1111-2222-3333-444444444444",
                "status": "completed",
                "agentq_local_ref": "6",
            }
        )

        self.assertEqual(task.ref, "6")

    def test_list_agentq_tasks_backfills_missing_local_refs(self) -> None:
        pending = TaskRecord(
            raw={
                "id": 6,
                "uuid": "pending-1111-2222-3333-444444444444",
                "status": "pending",
                "description": "Pending draft",
            }
        )
        completed = TaskRecord(
            raw={
                "id": 0,
                "uuid": "deadbeef-1111-2222-3333-444444444444",
                "status": "completed",
                "description": "Completed draft",
            }
        )
        store = HealingStore([pending, completed])

        tasks = store.list_agentq_tasks()

        by_description = {task.description: task for task in tasks}
        self.assertEqual(by_description["Pending draft"].ref, "6")
        self.assertEqual(by_description["Completed draft"].ref, "deadbeef")
        self.assertEqual(
            store.modified,
            [
                ("pending-1111-2222-3333-444444444444", "6"),
                ("deadbeef-1111-2222-3333-444444444444", "deadbeef"),
            ],
        )


if __name__ == "__main__":
    unittest.main()
