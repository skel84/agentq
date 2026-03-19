package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitCreatesGitHubScaffold(t *testing.T) {
	root := t.TempDir()

	result, err := Init(Options{
		RepoRoot:    root,
		ConfigPath:  "agentq.toml",
		Planner:     "github",
		Repo:        "skel84/example",
		TaskCommand: "/usr/bin/task",
	})
	if err != nil {
		t.Fatalf("init: %v", err)
	}

	if len(result.Created) == 0 {
		t.Fatalf("expected created files")
	}

	for _, path := range []string{
		"agentq.toml",
		".agentq-task/taskrc",
		".agentq-task/hooks/on-add.agentq.py",
		".codex/agentq.md",
		"AGENTS.md",
		"docs/plans/.gitkeep",
		"docs/tasks/.gitkeep",
	} {
		full := filepath.Join(root, path)
		if _, err := os.Stat(full); err != nil {
			t.Fatalf("expected %s: %v", path, err)
		}
	}

	configBody, err := os.ReadFile(filepath.Join(root, "agentq.toml"))
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if !strings.Contains(string(configBody), `repo = "skel84/example"`) {
		t.Fatalf("unexpected config body: %s", configBody)
	}
}

func TestInitIsIdempotentWithoutForce(t *testing.T) {
	root := t.TempDir()

	if _, err := Init(Options{
		RepoRoot:    root,
		ConfigPath:  "agentq.toml",
		Planner:     "github",
		Repo:        "skel84/example",
		TaskCommand: "/usr/bin/task",
	}); err != nil {
		t.Fatalf("first init: %v", err)
	}

	result, err := Init(Options{
		RepoRoot:    root,
		ConfigPath:  "agentq.toml",
		Planner:     "github",
		Repo:        "skel84/example",
		TaskCommand: "/usr/bin/task",
	})
	if err != nil {
		t.Fatalf("second init: %v", err)
	}
	if len(result.Updated) != 0 {
		t.Fatalf("expected no updates, got %#v", result.Updated)
	}
	if len(result.Skipped) == 0 {
		t.Fatalf("expected skipped files")
	}
}
