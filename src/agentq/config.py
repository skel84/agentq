from __future__ import annotations

import os
import shlex
import tomllib
from dataclasses import dataclass
from pathlib import Path


@dataclass(frozen=True)
class GitHubConfig:
    repo: str
    state: str = "all"
    limit: int = 200
    include_labels: tuple[str, ...] = ()
    exclude_labels: tuple[str, ...] = ()
    ready_label: str = "agent-ready"
    active_label: str = "agent-active"
    blocked_label: str = "agent-blocked"


@dataclass(frozen=True)
class LinearConfig:
    api_url: str = "https://api.linear.app/graphql"
    api_key: str | None = None
    api_key_env: str = "LINEAR_API_KEY"
    limit: int = 200
    page_size: int = 50
    timeout_seconds: int = 30
    team_keys: tuple[str, ...] = ()
    project_names: tuple[str, ...] = ()
    cycle_names: tuple[str, ...] = ()
    include_states: tuple[str, ...] = ()
    exclude_states: tuple[str, ...] = ()
    state_mapping: dict[str, str] | None = None

    def resolve_token(self) -> str:
        if self.api_key:
            return self.api_key
        token = os.getenv(self.api_key_env)
        if token:
            return token
        raise FileNotFoundError(
            f"Linear API token not found. Set {self.api_key_env} or configure linear.api_key."
        )


@dataclass(frozen=True)
class TaskwarriorConfig:
    command: tuple[str, ...] = ("task",)
    extra_args: tuple[str, ...] = ()
    agent_tag: str = "agentq"
    workdir: str | None = None


@dataclass(frozen=True)
class PlannerConfig:
    provider: str = "github"


@dataclass(frozen=True)
class AppConfig:
    planner: PlannerConfig
    github: GitHubConfig | None
    linear: LinearConfig | None
    taskwarrior: TaskwarriorConfig

    @classmethod
    def load(cls, path: str | Path) -> "AppConfig":
        config_path = Path(path)
        config_dir = config_path.resolve().parent
        data = tomllib.loads(config_path.read_text())
        planner_data = data.get("planner", {})
        github_data = data.get("github", {})
        linear_data = data.get("linear", {})
        task_data = data.get("taskwarrior", {})

        provider = planner_data.get("provider")
        if provider is None:
            if linear_data and not github_data:
                provider = "linear"
            elif github_data:
                provider = "github"
            else:
                raise FileNotFoundError(
                    "Missing planner configuration. Set [planner].provider to 'github' or 'linear'."
                )

        planner = PlannerConfig(provider=str(provider))

        github: GitHubConfig | None = None
        if github_data:
            github = GitHubConfig(
                repo=github_data["repo"],
                state=github_data.get("state", "all"),
                limit=int(github_data.get("limit", 200)),
                include_labels=tuple(github_data.get("include_labels", [])),
                exclude_labels=tuple(github_data.get("exclude_labels", [])),
                ready_label=github_data.get("ready_label", "agent-ready"),
                active_label=github_data.get("active_label", "agent-active"),
                blocked_label=github_data.get("blocked_label", "agent-blocked"),
            )

        linear: LinearConfig | None = None
        if linear_data:
            state_mapping = linear_data.get("state_mapping", {})
            linear = LinearConfig(
                api_url=linear_data.get("api_url", "https://api.linear.app/graphql"),
                api_key=linear_data.get("api_key"),
                api_key_env=linear_data.get("api_key_env", "LINEAR_API_KEY"),
                limit=int(linear_data.get("limit", 200)),
                page_size=int(linear_data.get("page_size", 50)),
                timeout_seconds=int(linear_data.get("timeout_seconds", 30)),
                team_keys=tuple(linear_data.get("team_keys", [])),
                project_names=tuple(linear_data.get("project_names", [])),
                cycle_names=tuple(linear_data.get("cycle_names", [])),
                include_states=tuple(linear_data.get("include_states", [])),
                exclude_states=tuple(linear_data.get("exclude_states", [])),
                state_mapping={
                    str(key): str(value) for key, value in state_mapping.items()
                },
            )

        command = task_data.get("command", ["task"])
        if isinstance(command, str):
            command = shlex.split(command)
        command = [cls._resolve_path_arg(config_dir, value) for value in command]

        extra_args = task_data.get("extra_args", [])
        if isinstance(extra_args, str):
            extra_args = shlex.split(extra_args)
        extra_args = [
            cls._resolve_taskwarrior_arg(config_dir, value) for value in extra_args
        ]

        taskwarrior = TaskwarriorConfig(
            command=tuple(command),
            extra_args=tuple(extra_args),
            agent_tag=task_data.get("agent_tag", "agentq"),
            workdir=str(config_dir),
        )
        return cls(
            planner=planner,
            github=github,
            linear=linear,
            taskwarrior=taskwarrior,
        )

    @staticmethod
    def _resolve_path_arg(base_dir: Path, value: str) -> str:
        path = Path(value)
        if path.is_absolute() or not any(sep in value for sep in ("/", os.sep)):
            return value
        return str((base_dir / path).resolve())

    @staticmethod
    def _resolve_taskwarrior_arg(base_dir: Path, value: str) -> str:
        if value.startswith("rc:"):
            return f"rc:{AppConfig._resolve_path_arg(base_dir, value[3:])}"
        for prefix in ("rc.data.location=", "rc.hooks.location="):
            if value.startswith(prefix):
                suffix = value[len(prefix) :]
                return f"{prefix}{AppConfig._resolve_path_arg(base_dir, suffix)}"
        return value
