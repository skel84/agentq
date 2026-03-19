from __future__ import annotations

import io
import unittest
from contextlib import redirect_stdout

from agentq.cli import print_rows


class ListRenderingTests(unittest.TestCase):
    def test_print_rows_compacts_github_refs(self) -> None:
        rows = [
            {
                "ref": "github:skel84/gpu_control_plane#42",
                "provider": "github",
                "mode": "tracked",
                "status": "pending",
                "exec_state": "active",
                "project": "gpu_control_plane",
                "milestone": "P1",
                "doc_status": "ready",
                "doc_path": "docs/plans/tracked-task.md",
                "description": "Tracked task",
                "dirty": "",
            }
        ]

        output = io.StringIO()
        with redirect_stdout(output):
            print_rows(rows)

        rendered = output.getvalue()
        self.assertIn("gh#42", rendered)
        self.assertNotIn("github:skel84/gpu_control_plane#42", rendered)
        self.assertIn("exec_state", rendered)
        self.assertNotIn("provider", rendered)
        self.assertNotIn("doc_path", rendered)

    def test_print_rows_preserves_local_refs(self) -> None:
        rows = [
            {
                "ref": "1",
                "provider": "github",
                "mode": "draft",
                "status": "pending",
                "exec_state": "queued",
                "project": "gpu_control_plane",
                "milestone": "",
                "doc_status": "draft",
                "doc_path": "docs/plans/test-draft-task.md",
                "description": "Draft task",
                "dirty": "",
            }
        ]

        output = io.StringIO()
        with redirect_stdout(output):
            print_rows(rows)

        rendered = output.getvalue()
        self.assertIn("1", rendered)
        self.assertNotIn("gh#1", rendered)

    def test_print_rows_wide_shows_full_columns(self) -> None:
        rows = [
            {
                "ref": "github:skel84/gpu_control_plane#42",
                "provider": "github",
                "mode": "tracked",
                "status": "pending",
                "exec_state": "active",
                "project": "gpu_control_plane",
                "milestone": "",
                "doc_status": "ready",
                "doc_path": "docs/plans/tracked-task.md",
                "description": "Tracked task",
                "dirty": "",
            }
        ]

        output = io.StringIO()
        with redirect_stdout(output):
            print_rows(rows, wide=True)

        rendered = output.getvalue()
        self.assertIn("provider", rendered)
        self.assertIn("doc_path", rendered)
        self.assertIn("gh#42", rendered)


if __name__ == "__main__":
    unittest.main()
