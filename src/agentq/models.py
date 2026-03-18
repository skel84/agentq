from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass
from datetime import UTC, datetime
from typing import Any

PUSH_FLAG_START = "start"
PUSH_FLAG_BLOCK = "block"
PUSH_FLAG_PR = "pr"
PUSH_FLAG_DONE = "done"

PUSH_FLAG_ORDER = (
    PUSH_FLAG_START,
    PUSH_FLAG_BLOCK,
    PUSH_FLAG_PR,
    PUSH_FLAG_DONE,
)

VALID_PUSH_FLAGS = set(PUSH_FLAG_ORDER)


def parse_iso_datetime(value: str) -> datetime:
    return datetime.fromisoformat(value.replace("Z", "+00:00")).astimezone(UTC)


def format_taskwarrior_datetime(value: datetime) -> str:
    return value.astimezone(UTC).strftime("%Y%m%dT%H%M%SZ")


def parse_taskwarrior_datetime(value: str | None) -> datetime | None:
    if not value:
        return None
    return datetime.strptime(value, "%Y%m%dT%H%M%SZ").replace(tzinfo=UTC)


def fingerprint_remote_fields(payload: dict[str, Any]) -> str:
    body = json.dumps(payload, sort_keys=True, separators=(",", ":"))
    return hashlib.sha256(body.encode("utf-8")).hexdigest()


def parse_github_remote_key(remote_key: str) -> tuple[str, int]:
    repo, number = remote_key.rsplit("#", 1)
    return repo, int(number)


def merge_push_flags(existing: str | None, *new_flags: str) -> str:
    flags = {flag.strip() for flag in (existing or "").split(",") if flag.strip()}
    flags.update(new_flags)
    ordered = [flag for flag in PUSH_FLAG_ORDER if flag in flags]
    return ",".join(ordered)


@dataclass(frozen=True)
class RemoteItem:
    uid: str
    provider: str
    remote_key: str
    local_project: str
    title: str
    url: str
    remote_status: str
    updated_at: datetime
    fingerprint: str
    labels: tuple[str, ...]
    assignee: str | None
    project_name: str | None
    cycle_name: str | None
    milestone_name: str | None


@dataclass
class TaskRecord:
    raw: dict[str, Any]

    @property
    def id(self) -> str | None:
        value = self.raw.get("id")
        return None if value in (None, "") else str(value)

    @property
    def uuid(self) -> str:
        return str(self.raw["uuid"])

    @property
    def uid(self) -> str:
        return str(self.raw.get("agentq_uid", ""))

    @property
    def local_ref(self) -> str | None:
        value = self.raw.get("agentq_local_ref")
        return None if value in (None, "") else str(value)

    @property
    def ref(self) -> str:
        if self.uid:
            return self.uid
        if self.local_ref:
            return self.local_ref
        if self.id not in (None, "0"):
            return str(self.id)
        return self.uuid

    @property
    def description(self) -> str:
        return str(self.raw.get("description", ""))

    @property
    def status(self) -> str:
        return str(self.raw.get("status", "pending"))

    @property
    def exec_state(self) -> str:
        return str(self.raw.get("agentq_exec_state", ""))

    @property
    def project(self) -> str | None:
        value = self.raw.get("project")
        return None if value in (None, "") else str(value)

    @property
    def remote_key(self) -> str:
        return str(self.raw.get("agentq_remote_key", ""))

    @property
    def remote_status(self) -> str:
        return str(self.raw.get("agentq_remote_status", ""))

    @property
    def remote_url(self) -> str | None:
        value = self.raw.get("agentq_remote_url")
        return None if value in (None, "") else str(value)

    @property
    def provider(self) -> str:
        return str(self.raw.get("agentq_provider", ""))

    @property
    def milestone(self) -> str | None:
        value = self.raw.get("agentq_milestone")
        return None if value in (None, "") else str(value)

    @property
    def doc_path(self) -> str | None:
        value = self.raw.get("agentq_doc_path")
        return None if value in (None, "") else str(value)

    @property
    def doc_type(self) -> str | None:
        value = self.raw.get("agentq_doc_type")
        return None if value in (None, "") else str(value)

    @property
    def doc_status(self) -> str | None:
        value = self.raw.get("agentq_doc_status")
        return None if value in (None, "") else str(value)

    @property
    def mode(self) -> str:
        return str(self.raw.get("agentq_mode", ""))

    @property
    def push_flags(self) -> tuple[str, ...]:
        raw_value = self.raw.get("agentq_push_flags", "")
        values = [flag.strip() for flag in str(raw_value).split(",") if flag.strip()]
        return tuple(values)

    @property
    def annotations(self) -> tuple[str, ...]:
        annotations = self.raw.get("annotations", [])
        if not isinstance(annotations, list):
            return ()
        values: list[str] = []
        for item in annotations:
            if isinstance(item, dict):
                description = item.get("description")
                if description:
                    values.append(str(description))
        return tuple(values)

    @property
    def pr_url(self) -> str | None:
        value = self.raw.get("agentq_pr_url")
        return None if value in (None, "") else str(value)

    @property
    def tags(self) -> tuple[str, ...]:
        tags = self.raw.get("tags", [])
        if not isinstance(tags, list):
            return ()
        return tuple(str(tag) for tag in tags)

    @property
    def depends(self) -> tuple[str, ...]:
        values = self.raw.get("depends", [])
        if not isinstance(values, list):
            return ()
        return tuple(str(value) for value in values if value)


def build_github_item(
    repo: str,
    number: int,
    title: str,
    url: str,
    state: str,
    labels: list[str],
    updated_at: str,
    ready_label: str,
    active_label: str,
    blocked_label: str,
    assignee: str | None = None,
    milestone: str | None = None,
) -> RemoteItem:
    label_set = set(labels)
    if state.lower() == "closed":
        remote_status = "done"
    elif blocked_label in label_set:
        remote_status = "blocked"
    elif active_label in label_set:
        remote_status = "active"
    else:
        remote_status = "ready"

    strategic_payload = {
        "title": title,
        "remote_status": remote_status,
        "labels": sorted(label_set & {ready_label, active_label, blocked_label}),
        "assignee": assignee,
        "project_name": milestone,
        "url": url,
    }
    return RemoteItem(
        uid=f"github:{repo}#{number}",
        provider="github",
        remote_key=f"{repo}#{number}",
        local_project=repo.rsplit("/", 1)[-1],
        title=title,
        url=url,
        remote_status=remote_status,
        updated_at=parse_iso_datetime(updated_at),
        fingerprint=fingerprint_remote_fields(strategic_payload),
        labels=tuple(sorted(label_set)),
        assignee=assignee,
        project_name=milestone,
        cycle_name=None,
        milestone_name=milestone,
    )
