package shadow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skel84/agentq/internal/native"
	"github.com/skel84/agentq/internal/taskwarrior"
)

func TestImportTaskwarrior(t *testing.T) {
	repoRoot := t.TempDir()
	store, err := native.Open(repoRoot)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	tasks := []taskwarrior.Task{
		{
			ID:              1,
			UUID:            "uuid-1",
			Description:     "Add planning impact command",
			Status:          "pending",
			Project:         "agentq",
			AgentQMode:      "draft",
			AgentQExecState: "active",
			AgentQProvider:  "github",
			AgentQDocPath:   "docs/plans/add-planning-impact-command.md",
		},
		{
			ID:              2,
			UUID:            "uuid-2",
			Description:     "Publish tracked issue",
			Status:          "pending",
			Project:         "agentq",
			AgentQMode:      "tracked",
			AgentQExecState: "queued",
			AgentQProvider:  "github",
			AgentQUID:       "github:skel84/agentq#42",
			AgentQRemoteKey: "42",
			AgentQRemoteURL: "https://github.com/skel84/agentq/issues/42",
			AgentQDocPath:   "docs/plans/publish-tracked-issue.md",
			AgentQBranch:    "feature/publish",
			AgentQPRURL:     "https://github.com/skel84/agentq/pull/99",
			Depends:         []string{"uuid-1"},
		},
	}

	result, err := ImportTaskwarrior(store, tasks)
	if err != nil {
		t.Fatalf("ImportTaskwarrior: %v", err)
	}
	if result.Created != 2 || result.Updated != 0 || result.Dependencies != 1 || result.DocsSynced != 2 {
		t.Fatalf("unexpected result: %#v", result)
	}

	imported, err := store.GetTask("2")
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if imported.SourceMode != "taskwarrior-tracked" {
		t.Fatalf("unexpected source mode %q", imported.SourceMode)
	}
	if imported.RemoteUID != "github:skel84/agentq#42" || imported.Branch != "feature/publish" {
		t.Fatalf("unexpected imported task: %#v", imported)
	}
	if imported.PlanningDocPath != "docs/plans/publish-tracked-issue.md" {
		t.Fatalf("unexpected planning doc path %q", imported.PlanningDocPath)
	}

	deps, err := store.TaskDependencies("2")
	if err != nil {
		t.Fatalf("TaskDependencies: %v", err)
	}
	if len(deps) != 1 || deps[0] != "1" {
		t.Fatalf("unexpected deps: %#v", deps)
	}

	taskDocPath := filepath.Join(repoRoot, "docs", "tasks", "2-publish-tracked-issue.md")
	body, err := os.ReadFile(taskDocPath)
	if err != nil {
		t.Fatalf("read task doc: %v", err)
	}
	text := string(body)
	for _, fragment := range []string{
		"- Planning doc: `docs/plans/publish-tracked-issue.md`",
		"- Source mode: `taskwarrior-tracked`",
		"- Provider: `github`",
		"No git metadata captured yet.",
	} {
		if !strings.Contains(text, fragment) {
			t.Fatalf("expected %q in %q", fragment, text)
		}
	}
}
