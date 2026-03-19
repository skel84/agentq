package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

type PlannerConfig struct {
	Provider string `toml:"provider"`
}

type GitHubConfig struct {
	Repo          string   `toml:"repo"`
	State         string   `toml:"state"`
	Limit         int      `toml:"limit"`
	IncludeLabels []string `toml:"include_labels"`
	ExcludeLabels []string `toml:"exclude_labels"`
	ReadyLabel    string   `toml:"ready_label"`
	ActiveLabel   string   `toml:"active_label"`
	BlockedLabel  string   `toml:"blocked_label"`
}

type LinearConfig struct {
	APIURL         string            `toml:"api_url"`
	APIKey         string            `toml:"api_key"`
	APIKeyEnv      string            `toml:"api_key_env"`
	Limit          int               `toml:"limit"`
	PageSize       int               `toml:"page_size"`
	TimeoutSeconds int               `toml:"timeout_seconds"`
	TeamKeys       []string          `toml:"team_keys"`
	ProjectNames   []string          `toml:"project_names"`
	CycleNames     []string          `toml:"cycle_names"`
	IncludeStates  []string          `toml:"include_states"`
	ExcludeStates  []string          `toml:"exclude_states"`
	StateMapping   map[string]string `toml:"state_mapping"`
}

type PlanningConfig struct {
	Enabled             bool   `toml:"enabled"`
	TriggerTag          string `toml:"trigger_tag"`
	DefaultLocalProject string `toml:"default_local_project"`
	DefaultMilestone    string `toml:"default_milestone"`
	DefaultDocDir       string `toml:"default_doc_dir"`
	DefaultDocType      string `toml:"default_doc_type"`
	DefaultDocStatus    string `toml:"default_doc_status"`
	DefaultDocExt       string `toml:"default_doc_ext"`
	AutoDocPath         bool   `toml:"auto_doc_path"`
	DefaultExecState    string `toml:"default_exec_state"`
}

type TaskwarriorConfig struct {
	Command   []string `toml:"command"`
	ExtraArgs []string `toml:"extra_args"`
	AgentTag  string   `toml:"agent_tag"`
	Workdir   string   `toml:"-"`
}

type AppConfig struct {
	Planner     PlannerConfig     `toml:"planner"`
	GitHub      *GitHubConfig     `toml:"github"`
	Linear      *LinearConfig     `toml:"linear"`
	Planning    PlanningConfig    `toml:"planning"`
	Taskwarrior TaskwarriorConfig `toml:"taskwarrior"`
}

func Load(path string) (*AppConfig, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg AppConfig
	if err := toml.Unmarshal(body, &cfg); err != nil {
		return nil, err
	}

	configPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	configDir := filepath.Dir(configPath)

	applyDefaults(&cfg)

	if cfg.Planner.Provider == "" {
		switch {
		case cfg.Linear != nil && cfg.GitHub == nil:
			cfg.Planner.Provider = "linear"
		case cfg.GitHub != nil:
			cfg.Planner.Provider = "github"
		default:
			return nil, fmt.Errorf(
				"missing planner configuration. set [planner].provider to 'github' or 'linear'",
			)
		}
	}

	for i, value := range cfg.Taskwarrior.Command {
		cfg.Taskwarrior.Command[i] = resolvePathArg(configDir, value)
	}
	for i, value := range cfg.Taskwarrior.ExtraArgs {
		cfg.Taskwarrior.ExtraArgs[i] = resolveTaskwarriorArg(configDir, value)
	}
	cfg.Taskwarrior.Workdir = configDir

	return &cfg, nil
}

func applyDefaults(cfg *AppConfig) {
	if cfg.GitHub != nil {
		if cfg.GitHub.State == "" {
			cfg.GitHub.State = "all"
		}
		if cfg.GitHub.Limit == 0 {
			cfg.GitHub.Limit = 200
		}
		if cfg.GitHub.ReadyLabel == "" {
			cfg.GitHub.ReadyLabel = "agent-ready"
		}
		if cfg.GitHub.ActiveLabel == "" {
			cfg.GitHub.ActiveLabel = "agent-active"
		}
		if cfg.GitHub.BlockedLabel == "" {
			cfg.GitHub.BlockedLabel = "agent-blocked"
		}
	}

	if cfg.Linear != nil {
		if cfg.Linear.APIURL == "" {
			cfg.Linear.APIURL = "https://api.linear.app/graphql"
		}
		if cfg.Linear.APIKeyEnv == "" {
			cfg.Linear.APIKeyEnv = "LINEAR_API_KEY"
		}
		if cfg.Linear.Limit == 0 {
			cfg.Linear.Limit = 200
		}
		if cfg.Linear.PageSize == 0 {
			cfg.Linear.PageSize = 50
		}
		if cfg.Linear.TimeoutSeconds == 0 {
			cfg.Linear.TimeoutSeconds = 30
		}
		if cfg.Linear.StateMapping == nil {
			cfg.Linear.StateMapping = map[string]string{}
		}
	}

	if len(cfg.Taskwarrior.Command) == 0 {
		cfg.Taskwarrior.Command = []string{"task"}
	}
	if cfg.Taskwarrior.AgentTag == "" {
		cfg.Taskwarrior.AgentTag = "agentq"
	}
}

func resolvePathArg(baseDir, value string) string {
	if value == "" {
		return value
	}
	if filepath.IsAbs(value) || !strings.ContainsAny(value, `/\`) {
		return value
	}
	return filepath.Clean(filepath.Join(baseDir, value))
}

func resolveTaskwarriorArg(baseDir, value string) string {
	if strings.HasPrefix(value, "rc:") {
		return "rc:" + resolvePathArg(baseDir, strings.TrimPrefix(value, "rc:"))
	}

	for _, prefix := range []string{"rc.data.location=", "rc.hooks.location="} {
		if strings.HasPrefix(value, prefix) {
			suffix := strings.TrimPrefix(value, prefix)
			return prefix + resolvePathArg(baseDir, suffix)
		}
	}
	return value
}
