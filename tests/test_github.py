from __future__ import annotations

import unittest

from agentq.config import GitHubConfig
from agentq.github import GitHubClient
from agentq.models import TaskRecord


class GitHubDraftBodyTests(unittest.TestCase):
    def test_draft_body_includes_planning_metadata_and_notes(self) -> None:
        client = GitHubClient(config=GitHubConfig(repo="skel84/agentq"))
        task = TaskRecord(
            raw={
                "id": 1,
                "uuid": "uuid-1",
                "description": "Track planning docs",
                "agentq_mode": "draft",
                "agentq_provider": "github",
                "agentq_doc_path": "docs/plans/track-planning-docs.md",
                "agentq_doc_type": "design",
                "agentq_doc_status": "draft",
                "agentq_milestone": "Bootstrap",
                "annotations": [
                    {"description": "Keep one primary planning doc per task."}
                ],
            }
        )

        body = client._draft_body(task)

        self.assertIn("Published from a local AgentQ draft task.", body)
        self.assertIn("- Planning doc: `docs/plans/track-planning-docs.md`", body)
        self.assertIn("- Doc type: `design`", body)
        self.assertIn("- Doc status: `draft`", body)
        self.assertIn("- Milestone: `Bootstrap`", body)
        self.assertIn("- Keep one primary planning doc per task.", body)


if __name__ == "__main__":
    unittest.main()
