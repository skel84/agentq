#!/usr/bin/env python3

from __future__ import annotations

import json
import sys
import tomllib
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
CONFIG_PATH = REPO_ROOT / "agentq.github.toml"


def load_defaults() -> dict[str, str]:
    data = tomllib.loads(CONFIG_PATH.read_text())
    planner = data.get("planner", {})
    provider = str(planner.get("provider", "github"))
    planning = data.get("planning", {})
    github = data.get("github", {})
    linear = data.get("linear", {})

    trigger_tag = str(planning.get("trigger_tag", "agentq"))
    default_project = str(planning.get("default_local_project", "")).strip()
    if not default_project:
        if provider == "github":
            repo = str(github.get("repo", "")).strip()
            default_project = repo.rsplit("/", 1)[-1] if repo else ""
        elif provider == "linear":
            projects = linear.get("project_names", [])
            teams = linear.get("team_keys", [])
            if projects:
                default_project = str(projects[0]).strip()
            elif teams:
                default_project = str(teams[0]).strip()

    return {
        "provider": provider,
        "trigger_tag": trigger_tag,
        "default_project": default_project,
        "default_milestone": str(planning.get("default_milestone", "")).strip(),
        "default_exec_state": str(planning.get("default_exec_state", "queued")).strip()
        or "queued",
    }


def main() -> int:
    task = json.load(sys.stdin)
    defaults = load_defaults()
    tags = set(task.get("tags", []) or [])
    if defaults["trigger_tag"] not in tags:
        print(json.dumps(task))
        return 0

    if task.get("agentq_uid") or task.get("agentq_mode") == "tracked":
        print(json.dumps(task))
        return 0

    tags.add(defaults["trigger_tag"])
    tags.add(defaults["provider"])
    task["tags"] = sorted(tags)
    task.setdefault("agentq_mode", "draft")
    task.setdefault("agentq_provider", defaults["provider"])
    task.setdefault("agentq_exec_state", defaults["default_exec_state"])
    if defaults["default_project"] and not task.get("project"):
        task["project"] = defaults["default_project"]
    if defaults["default_milestone"] and not task.get("agentq_milestone"):
        task["agentq_milestone"] = defaults["default_milestone"]
    print(json.dumps(task))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
