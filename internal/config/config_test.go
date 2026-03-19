package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadInfersProviderAndResolvesTaskwarriorPaths(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "agentq.toml")
	if err := os.WriteFile(
		configPath,
		[]byte(`
[github]
repo = "skel84/agentq"

[taskwarrior]
command = ["./bin/taskwarrior"]
extra_args = [
  "rc:.agentq-github-task/taskrc",
  "rc.data.location=.agentq-github-task/data",
  "rc.hooks.location=.agentq-github-task/hooks",
]
`),
		0o644,
	); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Planner.Provider != "github" {
		t.Fatalf("expected inferred provider github, got %q", cfg.Planner.Provider)
	}
	if got := cfg.Taskwarrior.Command[0]; got != filepath.Join(tempDir, "bin/taskwarrior") {
		t.Fatalf("unexpected command path: %q", got)
	}
	if got := cfg.Taskwarrior.ExtraArgs[0]; got != "rc:"+filepath.Join(tempDir, ".agentq-github-task/taskrc") {
		t.Fatalf("unexpected rc path: %q", got)
	}
	if got := cfg.Taskwarrior.ExtraArgs[1]; got != "rc.data.location="+filepath.Join(tempDir, ".agentq-github-task/data") {
		t.Fatalf("unexpected data path: %q", got)
	}
	if got := cfg.Taskwarrior.ExtraArgs[2]; got != "rc.hooks.location="+filepath.Join(tempDir, ".agentq-github-task/hooks") {
		t.Fatalf("unexpected hooks path: %q", got)
	}
}
