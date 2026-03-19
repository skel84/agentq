package native

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestInitCreatesLayoutAndSchema(t *testing.T) {
	repoRoot := t.TempDir()

	result, err := Init(repoRoot)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}

	for _, path := range []string{
		result.StateDir,
		filepath.Join(result.StateDir, "cache"),
		filepath.Join(result.StateDir, "exports"),
		result.TasksDir,
		result.PlansDir,
		result.DBPath,
	} {
		if _, err := filepath.Abs(path); err != nil {
			t.Fatalf("abs path %q: %v", path, err)
		}
	}

	version, err := SchemaVersion(result.DBPath)
	if err != nil {
		t.Fatalf("SchemaVersion: %v", err)
	}
	if version != schemaVersion {
		t.Fatalf("expected schema version %q, got %q", schemaVersion, version)
	}

	db, err := sql.Open("sqlite", result.DBPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	for _, table := range []string{
		"metadata",
		"plans",
		"tasks",
		"task_dependencies",
		"task_git_state",
		"sync_state",
		"generated_artifacts",
	} {
		var name string
		if err := db.QueryRow(
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`,
			table,
		).Scan(&name); err != nil {
			t.Fatalf("table %s missing: %v", table, err)
		}
	}
}

func TestInitIsIdempotent(t *testing.T) {
	repoRoot := t.TempDir()

	first, err := Init(repoRoot)
	if err != nil {
		t.Fatalf("first Init: %v", err)
	}
	second, err := Init(repoRoot)
	if err != nil {
		t.Fatalf("second Init: %v", err)
	}

	if first.DBPath != second.DBPath {
		t.Fatalf("expected same db path, got %q and %q", first.DBPath, second.DBPath)
	}
}

func TestAddPlanAndTask(t *testing.T) {
	repoRoot := t.TempDir()
	store, err := Open(repoRoot)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	plan, err := store.AddPlan("native-backend-v2", "Native Backend V2", "draft")
	if err != nil {
		t.Fatalf("AddPlan: %v", err)
	}
	if plan.DocPath != "docs/plans/native-backend-v2.md" {
		t.Fatalf("unexpected plan doc path %q", plan.DocPath)
	}

	task, err := store.AddTask(TaskInput{
		Ref:       "T-001",
		Title:     "Define task doc format",
		PlanRef:   plan.Ref,
		Status:    "pending",
		ExecState: "queued",
	})
	if err != nil {
		t.Fatalf("AddTask: %v", err)
	}
	if task.DocPath != "docs/tasks/T-001-define-task-doc-format.md" {
		t.Fatalf("unexpected task doc path %q", task.DocPath)
	}
	if task.PlanRef != plan.Ref {
		t.Fatalf("expected task to link to %q, got %q", plan.Ref, task.PlanRef)
	}
}
