from __future__ import annotations

import json
import subprocess
from dataclasses import dataclass, field

from agentq.config import GitHubConfig
from agentq.models import (
    RemoteItem,
    TaskRecord,
    build_github_item,
    parse_github_remote_key,
)


class GitHubCommandError(RuntimeError):
    pass


@dataclass
class GitHubClient:
    config: GitHubConfig
    provider: str = "github"
    _label_cache: set[str] | None = field(default=None, init=False, repr=False)

    def _run(self, *args: str) -> str:
        result = subprocess.run(
            ["gh", *args],
            check=False,
            capture_output=True,
            text=True,
        )
        if result.returncode != 0:
            raise GitHubCommandError(result.stderr.strip() or result.stdout.strip())
        return result.stdout

    def list_items(self) -> list[RemoteItem]:
        output = self._run(
            "issue",
            "list",
            "--repo",
            self.config.repo,
            "--limit",
            str(self.config.limit),
            "--state",
            self.config.state,
            "--json",
            "number,title,url,state,updatedAt,labels,assignees,milestone",
        )
        payload = json.loads(output)
        issues: list[RemoteItem] = []
        for item in payload:
            labels = [label["name"] for label in item.get("labels", [])]
            if self.config.include_labels and not set(
                self.config.include_labels
            ).issubset(labels):
                continue
            if self.config.exclude_labels and set(
                self.config.exclude_labels
            ).intersection(labels):
                continue

            assignees = item.get("assignees", [])
            assignee = assignees[0]["login"] if assignees else None
            milestone = (
                item.get("milestone", {}).get("title")
                if item.get("milestone")
                else None
            )
            issues.append(
                build_github_item(
                    repo=self.config.repo,
                    number=int(item["number"]),
                    title=str(item["title"]),
                    url=str(item["url"]),
                    state=str(item["state"]),
                    labels=labels,
                    updated_at=str(item["updatedAt"]),
                    ready_label=self.config.ready_label,
                    active_label=self.config.active_label,
                    blocked_label=self.config.blocked_label,
                    assignee=assignee,
                    milestone=milestone,
                )
            )
        return issues

    def create_from_draft(self, task: TaskRecord) -> RemoteItem:
        args = [
            "issue",
            "create",
            "--repo",
            self.config.repo,
            "--title",
            task.description,
            "--body",
            self._draft_body(task),
        ]
        if self.config.ready_label and self._label_exists(self.config.ready_label):
            args.extend(["--label", self.config.ready_label])
        if task.milestone:
            args.extend(["--milestone", task.milestone])
        output = self._run(*args).strip()
        if not output:
            raise GitHubCommandError("gh issue create returned no issue URL")
        return self._view_created_issue(output)

    def _view_created_issue(self, url: str) -> RemoteItem:
        output = self._run(
            "issue",
            "view",
            url,
            "--repo",
            self.config.repo,
            "--json",
            "number,title,url,state,updatedAt,labels,assignees,milestone",
        )
        payload = json.loads(output)
        labels = [label["name"] for label in payload.get("labels", [])]
        assignees = payload.get("assignees", [])
        assignee = assignees[0]["login"] if assignees else None
        milestone = (
            payload.get("milestone", {}).get("title")
            if payload.get("milestone")
            else None
        )
        return build_github_item(
            repo=self.config.repo,
            number=int(payload["number"]),
            title=str(payload["title"]),
            url=str(payload["url"]),
            state=str(payload["state"]),
            labels=labels,
            updated_at=str(payload["updatedAt"]),
            ready_label=self.config.ready_label,
            active_label=self.config.active_label,
            blocked_label=self.config.blocked_label,
            assignee=assignee,
            milestone=milestone,
        )

    def _draft_body(self, task: TaskRecord) -> str:
        sections = ["Published from a local AgentQ draft task."]

        planning_lines: list[str] = []
        if task.doc_path:
            planning_lines.append(f"- Planning doc: `{task.doc_path}`")
        if task.doc_type:
            planning_lines.append(f"- Doc type: `{task.doc_type}`")
        if task.doc_status:
            planning_lines.append(f"- Doc status: `{task.doc_status}`")
        if task.milestone:
            planning_lines.append(f"- Milestone: `{task.milestone}`")
        if planning_lines:
            sections.append("## Planning Metadata\n" + "\n".join(planning_lines))

        notes = [note.strip() for note in task.annotations if note.strip()]
        if notes:
            sections.append(
                "## Local Notes\n" + "\n".join(f"- {note}" for note in notes)
            )
        return "\n\n".join(sections)

    def _label_exists(self, label_name: str) -> bool:
        if self._label_cache is None:
            output = self._run(
                "label",
                "list",
                "--repo",
                self.config.repo,
                "--limit",
                "200",
                "--json",
                "name",
            )
            payload = json.loads(output)
            self._label_cache = {
                str(item["name"])
                for item in payload
                if isinstance(item, dict) and item.get("name")
            }
        return label_name in self._label_cache

    def transition_active(self, task: TaskRecord) -> None:
        repo, number = parse_github_remote_key(task.remote_key)
        args = [
            "issue",
            "edit",
            str(number),
            "--repo",
            repo,
            "--add-label",
            self.config.active_label,
        ]
        if self.config.ready_label:
            args.extend(["--remove-label", self.config.ready_label])
        if self.config.blocked_label:
            args.extend(["--remove-label", self.config.blocked_label])
        self._run(*args)

    def transition_blocked(self, task: TaskRecord) -> None:
        repo, number = parse_github_remote_key(task.remote_key)
        args = [
            "issue",
            "edit",
            str(number),
            "--repo",
            repo,
            "--add-label",
            self.config.blocked_label,
        ]
        if self.config.ready_label:
            args.extend(["--remove-label", self.config.ready_label])
        if self.config.active_label:
            args.extend(["--remove-label", self.config.active_label])
        self._run(*args)

    def ensure_pr_comment(self, task: TaskRecord) -> bool:
        pr_url = task.pr_url
        if not pr_url:
            return False
        repo, number = parse_github_remote_key(task.remote_key)
        output = self._run(
            "issue",
            "view",
            str(number),
            "--repo",
            repo,
            "--json",
            "comments",
        )
        payload = json.loads(output)
        for comment in payload.get("comments", []):
            body = str(comment.get("body", ""))
            if pr_url in body:
                return False
        self._run(
            "issue",
            "comment",
            str(number),
            "--repo",
            repo,
            "--body",
            f"PR opened: {pr_url}",
        )
        return True

    def ensure_closed(self, task: TaskRecord) -> bool:
        repo, number = parse_github_remote_key(task.remote_key)
        output = self._run(
            "issue",
            "view",
            str(number),
            "--repo",
            repo,
            "--json",
            "state",
        )
        payload = json.loads(output)
        if str(payload.get("state", "")).lower() == "closed":
            return False
        self._run(
            "issue",
            "close",
            str(number),
            "--repo",
            repo,
            "--comment",
            "Completed locally and pushed by AgentQ.",
        )
        return True
