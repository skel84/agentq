package taskwarrior

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skel84/agentq/internal/config"
)

func writeFakeTaskCommand(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "fake-task.sh")
	body := `#!/bin/sh
if [ "$1" = "status.any:" ] && [ "$2" = "+agentq" ] && [ "$3" = "export" ]; then
  cat <<'JSON'
[{"id":0,"uuid":"deleted-1111-2222-3333-444444444444","description":"Deleted draft","status":"deleted","agentq_local_ref":"1"},{"id":1,"uuid":"pending-5555-6666-7777-888888888888","description":"Pending draft","status":"pending","agentq_local_ref":"1","agentq_doc_path":"docs/plans/pending-draft.md"}]
JSON
  exit 0
fi
echo "unexpected args: $*" >&2
exit 1
`
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake task command: %v", err)
	}
	return path
}

func TestRequireRefIgnoresDeletedTaskShadow(t *testing.T) {
	store := NewStore(config.TaskwarriorConfig{
		Command:  []string{writeFakeTaskCommand(t)},
		AgentTag: "agentq",
	})

	task, err := store.RequireRef("1")
	if err != nil {
		t.Fatalf("require ref: %v", err)
	}
	if task.UUID != "pending-5555-6666-7777-888888888888" {
		t.Fatalf("unexpected uuid %q", task.UUID)
	}
	if task.DocPath() != "docs/plans/pending-draft.md" {
		t.Fatalf("unexpected doc path %q", task.DocPath())
	}
}

func TestListAgentQTasksFiltersDeletedTasks(t *testing.T) {
	store := NewStore(config.TaskwarriorConfig{
		Command:  []string{writeFakeTaskCommand(t)},
		AgentTag: "agentq",
	})

	tasks, err := store.ListAgentQTasks()
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected one live task, got %d", len(tasks))
	}
	if tasks[0].Status != "pending" {
		t.Fatalf("unexpected task status %q", tasks[0].Status)
	}
}
