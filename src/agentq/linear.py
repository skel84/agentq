from __future__ import annotations

import json
import urllib.error
import urllib.request
from dataclasses import dataclass

from agentq.config import LinearConfig
from agentq.models import (
    RemoteItem,
    TaskRecord,
    fingerprint_remote_fields,
    parse_iso_datetime,
)


class LinearCommandError(RuntimeError):
    pass


@dataclass
class LinearClient:
    config: LinearConfig

    provider: str = "linear"

    def _authorization_header(self) -> str:
        token = self.config.resolve_token()
        return token

    def _graphql(
        self, query: str, variables: dict[str, object] | None = None
    ) -> dict[str, object]:
        payload = {"query": query, "variables": variables or {}}
        request = urllib.request.Request(
            self.config.api_url,
            data=json.dumps(payload).encode("utf-8"),
            headers={
                "Content-Type": "application/json",
                "Authorization": self._authorization_header(),
            },
            method="POST",
        )
        try:
            with urllib.request.urlopen(
                request, timeout=self.config.timeout_seconds
            ) as response:
                body = response.read().decode("utf-8")
        except urllib.error.HTTPError as exc:
            detail = exc.read().decode("utf-8", errors="replace").strip()
            raise LinearCommandError(detail or str(exc)) from exc
        except urllib.error.URLError as exc:
            raise LinearCommandError(str(exc)) from exc

        payload = json.loads(body)
        errors = payload.get("errors") or []
        if errors:
            messages = []
            for error in errors:
                if isinstance(error, dict):
                    message = error.get("message")
                    if message:
                        messages.append(str(message))
            raise LinearCommandError(
                "; ".join(messages) or "Linear API returned GraphQL errors"
            )
        data = payload.get("data")
        if not isinstance(data, dict):
            raise LinearCommandError("Linear API returned no data")
        return data

    def _issues_filter(self) -> dict[str, object]:
        issue_filter: dict[str, object] = {}
        if self.config.team_keys:
            issue_filter["team"] = {"key": {"in": list(self.config.team_keys)}}
        if self.config.project_names:
            issue_filter["project"] = {"name": {"in": list(self.config.project_names)}}
        if self.config.cycle_names:
            issue_filter["cycle"] = {"name": {"in": list(self.config.cycle_names)}}
        if self.config.include_states:
            issue_filter["state"] = {"name": {"in": list(self.config.include_states)}}
        elif self.config.exclude_states:
            issue_filter["state"] = {"name": {"nin": list(self.config.exclude_states)}}
        return issue_filter

    def list_items(self) -> list[RemoteItem]:
        query = """
        query AgentQIssues($first: Int!, $after: String, $filter: IssueFilter) {
          issues(first: $first, after: $after, filter: $filter) {
            nodes {
              id
              identifier
              title
              url
              updatedAt
              state {
                id
                name
                type
                position
              }
              team {
                id
                key
                name
              }
              project {
                name
              }
              cycle {
                name
              }
              labels {
                nodes {
                  name
                }
              }
              assignee {
                name
              }
            }
            pageInfo {
              hasNextPage
              endCursor
            }
          }
        }
        """
        items: list[RemoteItem] = []
        after: str | None = None
        fetched = 0
        issue_filter = self._issues_filter()
        while fetched < self.config.limit:
            first = min(self.config.page_size, self.config.limit - fetched)
            data = self._graphql(
                query,
                {"first": first, "after": after, "filter": issue_filter or None},
            )
            issues = data["issues"]
            nodes = issues.get("nodes", [])
            for node in nodes:
                if not isinstance(node, dict):
                    continue
                items.append(self._build_item(node))
            fetched += len(nodes)
            page_info = issues.get("pageInfo", {})
            if not page_info.get("hasNextPage"):
                break
            after = page_info.get("endCursor")
            if not after:
                break
        return items

    def create_from_draft(self, task: TaskRecord) -> RemoteItem:
        raise LinearCommandError(
            "Publishing draft tasks is not implemented for Linear yet"
        )

    def _build_item(self, node: dict[str, object]) -> RemoteItem:
        identifier = str(node["identifier"])
        state = node.get("state") or {}
        state_name = str(state.get("name", ""))
        state_type = str(state.get("type", ""))
        labels_nodes = (node.get("labels") or {}).get("nodes", [])
        labels = sorted(
            str(label.get("name"))
            for label in labels_nodes
            if isinstance(label, dict) and label.get("name")
        )
        team = node.get("team") or {}
        project = node.get("project") or {}
        cycle = node.get("cycle") or {}
        assignee = node.get("assignee") or {}
        remote_status = self._normalize_state(state_name, state_type)
        strategic_payload = {
            "title": str(node["title"]),
            "remote_status": remote_status,
            "state_name": state_name,
            "state_type": state_type,
            "project_name": project.get("name"),
            "cycle_name": cycle.get("name"),
            "assignee": assignee.get("name"),
            "url": str(node["url"]),
        }
        local_project = str(project.get("name") or team.get("key") or "linear")
        milestone_name = str(cycle.get("name") or project.get("name") or "") or None
        return RemoteItem(
            uid=f"linear:{identifier}",
            provider="linear",
            remote_key=identifier,
            local_project=local_project,
            title=str(node["title"]),
            url=str(node["url"]),
            remote_status=remote_status,
            updated_at=parse_iso_datetime(str(node["updatedAt"])),
            fingerprint=fingerprint_remote_fields(strategic_payload),
            labels=tuple(labels),
            assignee=str(assignee.get("name")) if assignee.get("name") else None,
            project_name=str(project.get("name")) if project.get("name") else None,
            cycle_name=str(cycle.get("name")) if cycle.get("name") else None,
            milestone_name=milestone_name,
        )

    def _normalize_state(self, state_name: str, state_type: str) -> str:
        mapped = self.config.state_mapping.get(state_name)
        if mapped:
            return mapped
        type_mapping = {
            "backlog": "ready",
            "unstarted": "ready",
            "triage": "ready",
            "started": "active",
            "completed": "done",
            "canceled": "canceled",
        }
        return type_mapping.get(state_type, "ready")

    def _issue_context(self, identifier: str) -> dict[str, object]:
        query = """
        query AgentQIssue($id: String!) {
          issue(id: $id) {
            id
            identifier
            state {
              id
              name
              type
              position
            }
            team {
              id
              key
              states {
                nodes {
                  id
                  name
                  type
                  position
                }
              }
            }
            comments(first: 50) {
              nodes {
                body
              }
            }
          }
        }
        """
        data = self._graphql(query, {"id": identifier})
        issue = data.get("issue")
        if not isinstance(issue, dict):
            raise LinearCommandError(f"Linear issue not found: {identifier}")
        return issue

    def _select_state_id(self, issue: dict[str, object], target_status: str) -> str:
        team = issue.get("team") or {}
        states = (team.get("states") or {}).get("nodes", [])
        candidates: list[dict[str, object]] = [
            state for state in states if isinstance(state, dict) and state.get("id")
        ]
        by_mapping = [
            state
            for state in candidates
            if self._normalize_state(
                str(state.get("name", "")), str(state.get("type", ""))
            )
            == target_status
        ]
        if by_mapping:
            by_mapping.sort(key=lambda state: int(state.get("position", 0)))
            return str(by_mapping[0]["id"])

        if target_status == "active":
            started = [
                state for state in candidates if str(state.get("type", "")) == "started"
            ]
            if started:
                started.sort(key=lambda state: int(state.get("position", 0)))
                return str(started[0]["id"])
        if target_status == "done":
            completed = [
                state
                for state in candidates
                if str(state.get("type", "")) == "completed"
            ]
            if completed:
                completed.sort(key=lambda state: int(state.get("position", 0)))
                return str(completed[0]["id"])

        raise LinearCommandError(
            f"Unable to find a Linear workflow state for target status '{target_status}'"
        )

    def _update_issue_state(self, identifier: str, target_status: str) -> None:
        issue = self._issue_context(identifier)
        current_state = issue.get("state") or {}
        current_status = self._normalize_state(
            str(current_state.get("name", "")),
            str(current_state.get("type", "")),
        )
        if current_status == target_status:
            return
        state_id = self._select_state_id(issue, target_status)
        mutation = """
        mutation AgentQIssueUpdate($id: String!, $stateId: String!) {
          issueUpdate(id: $id, input: { stateId: $stateId }) {
            success
          }
        }
        """
        data = self._graphql(mutation, {"id": identifier, "stateId": state_id})
        payload = data.get("issueUpdate") or {}
        if not payload.get("success"):
            raise LinearCommandError(
                f"Failed to update Linear issue state for {identifier}"
            )

    def transition_active(self, task: TaskRecord) -> None:
        self._update_issue_state(task.remote_key, "active")

    def transition_blocked(self, task: TaskRecord) -> None:
        self._update_issue_state(task.remote_key, "blocked")

    def ensure_pr_comment(self, task: TaskRecord) -> bool:
        pr_url = task.pr_url
        if not pr_url:
            return False
        issue = self._issue_context(task.remote_key)
        comments = (issue.get("comments") or {}).get("nodes", [])
        for comment in comments:
            if isinstance(comment, dict) and pr_url in str(comment.get("body", "")):
                return False
        mutation = """
        mutation AgentQCommentCreate($issueId: String!, $body: String!) {
          commentCreate(input: { issueId: $issueId, body: $body }) {
            success
          }
        }
        """
        data = self._graphql(
            mutation,
            {
                "issueId": str(issue["id"]),
                "body": f"PR opened: {pr_url}",
            },
        )
        payload = data.get("commentCreate") or {}
        if not payload.get("success"):
            raise LinearCommandError(
                f"Failed to create Linear comment for {task.remote_key}"
            )
        return True

    def ensure_closed(self, task: TaskRecord) -> bool:
        issue = self._issue_context(task.remote_key)
        current_state = issue.get("state") or {}
        current_status = self._normalize_state(
            str(current_state.get("name", "")),
            str(current_state.get("type", "")),
        )
        if current_status == "done":
            return False
        self._update_issue_state(task.remote_key, "done")
        return True
