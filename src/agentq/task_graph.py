from __future__ import annotations

import re
from pathlib import Path
from typing import Iterable

from agentq.models import TaskRecord

DEFAULT_TASK_GRAPH_PATH = Path("docs/plans/task-dependency-graph.md")


def _ref_sort_key(ref: str) -> tuple[int, int | str]:
    try:
        return (0, int(ref))
    except ValueError:
        return (1, ref)


def sort_tasks(tasks: Iterable[TaskRecord]) -> list[TaskRecord]:
    return sorted(tasks, key=lambda task: _ref_sort_key(task.ref))


def _node_id(task: TaskRecord) -> str:
    ref = task.ref
    if ref.isdigit():
        return f"T{ref}"
    value = re.sub(r"[^A-Za-z0-9_]+", "_", ref).strip("_")
    if not value:
        value = task.uuid.replace("-", "_")
    return f"T_{value}"


def _node_label(task: TaskRecord) -> str:
    text = f"{task.ref} {task.description}".strip()
    return text.replace('"', "'")


def _resolve_output_path(repo_root: Path, output_path: str | None) -> Path:
    path = Path(output_path) if output_path else DEFAULT_TASK_GRAPH_PATH
    if path.is_absolute():
        return path
    return (repo_root / path).resolve()


def render_task_graph_markdown(
    tasks: Iterable[TaskRecord], include_completed: bool = False
) -> str:
    all_tasks = sort_tasks(tasks)
    visible_tasks = [
        task for task in all_tasks if include_completed or task.status != "completed"
    ]
    visible_by_uuid = {task.uuid: task for task in visible_tasks}
    all_by_uuid = {task.uuid: task for task in all_tasks}

    lines = [
        "# Task Dependency Graph",
        "",
        "Generated from local AgentQ tasks.",
        "",
        "```mermaid",
        "flowchart TD",
    ]

    if not visible_tasks:
        lines.append('  Empty["No open AgentQ tasks"]')
    else:
        for task in visible_tasks:
            lines.append(f'  {_node_id(task)}["{_node_label(task)}"]')

        edges: list[str] = []
        for task in visible_tasks:
            for dep_uuid in task.depends:
                dependency = visible_by_uuid.get(dep_uuid)
                if dependency is None:
                    continue
                edges.append(f"  {_node_id(dependency)} --> {_node_id(task)}")
        if edges:
            lines.append("")
            lines.extend(edges)

    lines.extend(["```", "", "## Tasks", ""])

    if not visible_tasks:
        lines.append("- No open AgentQ tasks.")
    else:
        for task in visible_tasks:
            dep_refs = [
                all_by_uuid[dep_uuid].ref
                for dep_uuid in task.depends
                if dep_uuid in all_by_uuid
            ]
            dep_text = ", ".join(sorted(dep_refs, key=_ref_sort_key)) or "-"
            lines.append(
                f"- `{task.ref}` `{task.status}` `{task.exec_state or '-'}` "
                f"{task.description} (depends: {dep_text})"
            )

    lines.append("")
    return "\n".join(lines)


def write_task_graph_markdown(
    tasks: Iterable[TaskRecord],
    repo_root: Path,
    output_path: str | None = None,
    include_completed: bool = False,
) -> Path:
    target = _resolve_output_path(repo_root, output_path)
    target.parent.mkdir(parents=True, exist_ok=True)
    body = render_task_graph_markdown(tasks, include_completed=include_completed)
    target.write_text(body, encoding="utf-8")
    return target
