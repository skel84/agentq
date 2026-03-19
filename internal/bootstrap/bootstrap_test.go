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

	hookInfo, err := os.Stat(filepath.Join(root, ".agentq-task/hooks/on-add.agentq.py"))
	if err != nil {
		t.Fatalf("stat hook: %v", err)
	}
	if hookInfo.Mode().Perm() != 0o755 {
		t.Fatalf("expected executable hook, got %#o", hookInfo.Mode().Perm())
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

func TestInitRepairsHookPermissionsWithoutForce(t *testing.T) {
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

	hookPath := filepath.Join(root, ".agentq-task", "hooks", "on-add.agentq.py")
	if err := os.Chmod(hookPath, 0o644); err != nil {
		t.Fatalf("chmod hook: %v", err)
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
	if len(result.Updated) == 0 {
		t.Fatalf("expected hook permission repair to count as an update")
	}

	hookInfo, err := os.Stat(hookPath)
	if err != nil {
		t.Fatalf("stat hook: %v", err)
	}
	if hookInfo.Mode().Perm() != 0o755 {
		t.Fatalf("expected repaired executable hook, got %#o", hookInfo.Mode().Perm())
	}
}
