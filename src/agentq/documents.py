from __future__ import annotations

from pathlib import Path

from agentq.models import TaskRecord


def resolve_doc_path(repo_root: Path, doc_path: str) -> Path:
    raw_path = Path(doc_path)
    if raw_path.is_absolute():
        raise ValueError("agentq_doc_path must be relative to the repo root")

    root = repo_root.resolve()
    target = (root / raw_path).resolve()
    if not target.is_relative_to(root):
        raise ValueError("agentq_doc_path must stay inside the repo root")
    return target


def render_doc_template(task: TaskRecord) -> str:
    lines = [f"# {task.description}", ""]

    lines.append("## Metadata")
    lines.append(f"- Task ref: `{task.ref}`")
    lines.append(f"- Task mode: `{task.mode or 'draft'}`")
    if task.provider:
        lines.append(f"- Provider: `{task.provider}`")
    if task.project:
        lines.append(f"- Project: `{task.project}`")
    if task.milestone:
        lines.append(f"- Milestone: `{task.milestone}`")
    if task.doc_type:
        lines.append(f"- Doc type: `{task.doc_type}`")
    if task.doc_status:
        lines.append(f"- Doc status: `{task.doc_status}`")
    if task.remote_key:
        lines.append(f"- Remote key: `{task.remote_key}`")
    if task.remote_url:
        lines.append(f"- Remote URL: {task.remote_url}")
    lines.extend(["", "## Context", "", "## Goals", "", "## Proposed Design", ""])

    if task.annotations:
        lines.append("## Existing Notes")
        lines.append("")
        for note in task.annotations:
            lines.append(f"- {note}")
        lines.append("")

    lines.extend(["## Open Questions", ""])
    return "\n".join(lines)


def init_doc_file(task: TaskRecord, repo_root: Path, force: bool = False) -> Path:
    if not task.doc_path:
        raise ValueError(f"Task {task.ref} has no agentq_doc_path metadata")

    target = resolve_doc_path(repo_root, task.doc_path)
    if target.exists() and not force:
        raise FileExistsError(f"Doc already exists: {target}")

    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(render_doc_template(task), encoding="utf-8")
    return target
