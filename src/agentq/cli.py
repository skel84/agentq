from __future__ import annotations

import argparse
import sys
from pathlib import Path

from agentq.config import AppConfig
from agentq.github import GitHubClient
from agentq.linear import LinearClient
from agentq.service import AgentQService
from agentq.taskstore import TaskStoreError, TaskwarriorStore


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="agentq")
    parser.add_argument(
        "--config",
        default="agentq.toml",
        help="Path to agentq.toml configuration file",
    )
    subparsers = parser.add_subparsers(dest="command", required=True)

    list_parser = subparsers.add_parser("list", help="List local AgentQ tasks")
    list_parser.add_argument("--wide", action="store_true")
    list_parser.set_defaults(handler=handle_list)

    graph_parser = subparsers.add_parser("graph", help="Render local AgentQ graphs")
    graph_subparsers = graph_parser.add_subparsers(dest="graph_command", required=True)

    graph_tasks_parser = graph_subparsers.add_parser(
        "tasks", help="Write a Mermaid graph of local task dependencies"
    )
    graph_tasks_parser.add_argument("--output")
    graph_tasks_parser.add_argument("--include-completed", action="store_true")
    graph_tasks_parser.set_defaults(handler=handle_graph_tasks)

    doc_parser = subparsers.add_parser("doc", help="Work with task planning docs")
    doc_subparsers = doc_parser.add_subparsers(dest="doc_command", required=True)

    doc_init_parser = doc_subparsers.add_parser(
        "init", help="Create the planning doc file for a task"
    )
    doc_init_parser.add_argument("ref")
    doc_init_parser.add_argument("--force", action="store_true")
    doc_init_parser.set_defaults(handler=handle_doc_init)

    publish_parser = subparsers.add_parser(
        "publish", help="Publish a local draft task to the configured planner"
    )
    publish_parser.add_argument("ref")
    publish_parser.set_defaults(handler=handle_publish)

    start_parser = subparsers.add_parser(
        "start", help="Mark a task as started by AgentQ ref"
    )
    start_parser.add_argument("ref")
    start_parser.add_argument("--agent", required=True)
    start_parser.set_defaults(handler=handle_start)

    block_parser = subparsers.add_parser(
        "block", help="Mark a task as blocked by AgentQ ref"
    )
    block_parser.add_argument("ref")
    block_parser.add_argument("--reason", required=True)
    block_parser.set_defaults(handler=handle_block)

    pr_parser = subparsers.add_parser("pr", help="Attach a PR URL by AgentQ ref")
    pr_parser.add_argument("ref")
    pr_parser.add_argument("--url", required=True)
    pr_parser.set_defaults(handler=handle_pr)

    done_parser = subparsers.add_parser(
        "done", help="Complete a task locally by AgentQ ref"
    )
    done_parser.add_argument("ref")
    done_parser.set_defaults(handler=handle_done)

    doctor_parser = subparsers.add_parser("doctor", help="Check local AgentQ tasks")
    doctor_parser.set_defaults(handler=handle_doctor)

    sync_parser = subparsers.add_parser("sync", help="Pull or push sync actions")
    sync_subparsers = sync_parser.add_subparsers(dest="sync_command", required=True)

    pull_parser = sync_subparsers.add_parser(
        "pull", help="Pull issues from the configured planner"
    )
    pull_parser.set_defaults(handler=handle_sync_pull)

    push_parser = sync_subparsers.add_parser(
        "push", help="Push local events to the configured planner"
    )
    push_parser.set_defaults(handler=handle_sync_push)

    return parser


def create_service(config_path: str | Path) -> AgentQService:
    config = AppConfig.load(config_path)
    if config.planner.provider == "github":
        if config.github is None:
            raise FileNotFoundError(
                "Missing [github] configuration for planner provider 'github'."
            )
        planner = GitHubClient(config.github)
    elif config.planner.provider == "linear":
        if config.linear is None:
            raise FileNotFoundError(
                "Missing [linear] configuration for planner provider 'linear'."
            )
        planner = LinearClient(config.linear)
    else:
        raise FileNotFoundError(
            f"Unsupported planner provider '{config.planner.provider}'."
        )
    return AgentQService(
        planner=planner,
        store=TaskwarriorStore(config.taskwarrior),
    )


def compact_display_ref(ref: str) -> str:
    if ref.startswith("github:"):
        prefix, separator, suffix = ref.rpartition("#")
        if prefix and separator and suffix:
            return f"gh#{suffix}"
        return ref
    if ref.startswith("linear:"):
        identifier = ref.removeprefix("linear:").strip()
        if identifier:
            return f"lin#{identifier}"
    return ref


COMPACT_HEADERS = ["ref", "exec_state", "status", "description"]
WIDE_HEADERS = [
    "ref",
    "provider",
    "mode",
    "status",
    "exec_state",
    "project",
    "milestone",
    "doc_status",
    "doc_path",
    "description",
    "dirty",
]


def print_rows(rows: list[dict[str, str]], *, wide: bool = False) -> None:
    if not rows:
        print("No AgentQ tasks found.")
        return
    headers = WIDE_HEADERS if wide else COMPACT_HEADERS
    display_rows: list[dict[str, str]] = []
    widths = {header: len(header) for header in headers}
    for row in rows:
        display_row = dict(row)
        display_row["ref"] = compact_display_ref(str(display_row.get("ref", "")))
        display_rows.append(display_row)
        for header in headers:
            widths[header] = max(widths[header], len(str(display_row.get(header, ""))))
    line = "  ".join(header.ljust(widths[header]) for header in headers)
    print(line)
    print("  ".join("-" * widths[header] for header in headers))
    for row in display_rows:
        print(
            "  ".join(
                str(row.get(header, "")).ljust(widths[header]) for header in headers
            )
        )


def handle_list(args: argparse.Namespace, service: AgentQService) -> int:
    print_rows(service.store.list_rows(), wide=args.wide)
    return 0


def handle_graph_tasks(args: argparse.Namespace, service: AgentQService) -> int:
    path = service.graph_tasks(
        output_path=args.output, include_completed=args.include_completed
    )
    print(f"Wrote {path}")
    return 0


def handle_doc_init(args: argparse.Namespace, service: AgentQService) -> int:
    path = service.init_doc(args.ref, force=args.force)
    print(f"Initialized {path}")
    return 0


def handle_publish(args: argparse.Namespace, service: AgentQService) -> int:
    task = service.publish(args.ref)
    print(f"Published {task.uid}")
    return 0


def handle_start(args: argparse.Namespace, service: AgentQService) -> int:
    task = service.start(args.ref, args.agent)
    print(f"Started {task.ref}")
    return 0


def handle_block(args: argparse.Namespace, service: AgentQService) -> int:
    task = service.block(args.ref, args.reason)
    print(f"Blocked {task.ref}")
    return 0


def handle_pr(args: argparse.Namespace, service: AgentQService) -> int:
    task = service.pr(args.ref, args.url)
    print(f"Attached PR to {task.ref}")
    return 0


def handle_done(args: argparse.Namespace, service: AgentQService) -> int:
    task = service.done(args.ref)
    print(f"Completed {task.ref}")
    return 0


def handle_doctor(args: argparse.Namespace, service: AgentQService) -> int:
    issues = service.doctor()
    if not issues:
        print("Doctor is clean.")
        return 0
    for issue in issues:
        print(issue)
    return 1


def handle_sync_pull(args: argparse.Namespace, service: AgentQService) -> int:
    result = service.sync_pull()
    print(
        f"Pull complete: created={result.created} updated={result.updated} "
        f"completed={result.completed} skipped_closed={result.skipped_closed}"
    )
    return 0


def handle_sync_push(args: argparse.Namespace, service: AgentQService) -> int:
    result = service.sync_push()
    print(f"Push complete: pushed={result.pushed} failed={result.failed}")
    return 0 if result.failed == 0 else 1


def main_cli(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    try:
        service = create_service(args.config)
        return args.handler(args, service)
    except FileNotFoundError as exc:
        print(str(exc), file=sys.stderr)
        return 2
    except TaskStoreError as exc:
        print(f"Taskwarrior error: {exc}", file=sys.stderr)
        return 2
    except Exception as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 1
