from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from agentq.models import TaskRecord
from agentq.task_graph import render_task_graph_markdown, write_task_graph_markdown


def make_task(
    ref: str,
    uuid: str,
    description: str,
    *,
    status: str = "pending",
    exec_state: str = "queued",
    depends: list[str] | None = None,
) -> TaskRecord:
    return TaskRecord(
        raw={
            "id": int(ref) if ref.isdigit() else None,
            "uuid": uuid,
            "description": description,
            "status": status,
            "agentq_exec_state": exec_state,
            "depends": depends or [],
        }
    )


class TaskGraphTests(unittest.TestCase):
    def test_render_task_graph_marks_nodes_and_edges(self) -> None:
        task_1 = make_task("1", "uuid-1", "Impact")
        task_2 = make_task("2", "uuid-2", "Lint")
        task_4 = make_task("4", "uuid-4", "Enrich", depends=["uuid-1"])
        task_5 = make_task("5", "uuid-5", "Split", depends=["uuid-2", "uuid-4"])

        body = render_task_graph_markdown([task_5, task_2, task_4, task_1])

        self.assertIn('T1["1 Impact"]', body)
        self.assertIn('T2["2 Lint"]', body)
        self.assertIn('T4["4 Enrich"]', body)
        self.assertIn('T5["5 Split"]', body)
        self.assertIn("T1 --> T4", body)
        self.assertIn("T2 --> T5", body)
        self.assertIn("T4 --> T5", body)
        self.assertIn("`5` `pending` `queued` Split (depends: 2, 4)", body)

    def test_render_task_graph_excludes_completed_by_default(self) -> None:
        task_0 = make_task("0", "uuid-0", "Done", status="completed", exec_state="done")
        task_1 = make_task("1", "uuid-1", "Open")

        body = render_task_graph_markdown([task_0, task_1])

        self.assertNotIn('T0["0 Done"]', body)
        self.assertIn('T1["1 Open"]', body)

    def test_write_task_graph_markdown_writes_default_file(self) -> None:
        task_1 = make_task("1", "uuid-1", "Impact")
        with tempfile.TemporaryDirectory() as tmpdir:
            repo_root = Path(tmpdir)

            path = write_task_graph_markdown([task_1], repo_root=repo_root)

            self.assertEqual(
                path,
                (repo_root / "docs" / "plans" / "task-dependency-graph.md").resolve(),
            )
            self.assertTrue(path.exists())
            self.assertIn("# Task Dependency Graph", path.read_text(encoding="utf-8"))


if __name__ == "__main__":
    unittest.main()
