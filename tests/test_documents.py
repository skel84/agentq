from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from agentq.documents import init_doc_file, render_doc_template, resolve_doc_path
from agentq.models import TaskRecord


def make_task(**overrides: object) -> TaskRecord:
    raw = {
        "id": 1,
        "uuid": "uuid-1",
        "description": "Plan doc metadata",
        "project": "agentq",
        "agentq_mode": "draft",
        "agentq_provider": "github",
        "agentq_doc_path": "docs/plans/plan-doc-metadata.md",
        "agentq_doc_type": "design",
        "agentq_doc_status": "draft",
        "agentq_milestone": "Bootstrap",
        "annotations": [{"description": "Start with one primary doc per task."}],
    }
    raw.update(overrides)
    return TaskRecord(raw=raw)


class DocumentTests(unittest.TestCase):
    def test_render_doc_template_includes_task_metadata(self) -> None:
        task = make_task()

        body = render_doc_template(task)

        self.assertIn("# Plan doc metadata", body)
        self.assertIn("- Task ref: `1`", body)
        self.assertIn("- Doc type: `design`", body)
        self.assertIn("- Doc status: `draft`", body)
        self.assertIn("- Start with one primary doc per task.", body)

    def test_init_doc_file_creates_markdown_at_relative_path(self) -> None:
        task = make_task()
        with tempfile.TemporaryDirectory() as tmpdir:
            repo_root = Path(tmpdir)

            path = init_doc_file(task, repo_root=repo_root)

            self.assertTrue(path.exists())
            self.assertEqual(
                path,
                (repo_root / "docs" / "plans" / "plan-doc-metadata.md").resolve(),
            )
            self.assertIn("# Plan doc metadata", path.read_text(encoding="utf-8"))

    def test_resolve_doc_path_rejects_repo_escape(self) -> None:
        with tempfile.TemporaryDirectory() as tmpdir:
            repo_root = Path(tmpdir)

            with self.assertRaises(ValueError):
                resolve_doc_path(repo_root, "../outside.md")


if __name__ == "__main__":
    unittest.main()
