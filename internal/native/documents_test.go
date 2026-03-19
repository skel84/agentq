package native

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderTaskDocIncludesGeneratedBlocks(t *testing.T) {
	body := RenderTaskDoc(TaskDoc{
		Title:       "Define native schema",
		Ref:         "67ba809a",
		Status:      "pending",
		ExecState:   "active",
		Provider:    "github",
		PlanRef:     "native-backend-v2",
		PlanDocPath: "docs/plans/native-backend-v2.md",
	})

	for _, fragment := range []string{
		"# Define native schema",
		"## Intent",
		GeneratedStart("task-state"),
		GeneratedEnd("task-state"),
		GeneratedStart("git-snapshot"),
		GeneratedEnd("git-snapshot"),
		"- Plan ref: `native-backend-v2`",
	} {
		if !strings.Contains(body, fragment) {
			t.Fatalf("expected %q in %q", fragment, body)
		}
	}
}

func TestRenderPlanDocIncludesGeneratedBlocks(t *testing.T) {
	body := RenderPlanDoc(PlanDoc{
		Title:  "Native backend v2",
		Ref:    "native-backend-v2",
		Status: "draft",
	})

	for _, fragment := range []string{
		"## Context",
		"## Non-Goals",
		GeneratedStart("plan-summary"),
		GeneratedEnd("plan-summary"),
		GeneratedStart("linked-tasks"),
		GeneratedEnd("linked-tasks"),
	} {
		if !strings.Contains(body, fragment) {
			t.Fatalf("expected %q in %q", fragment, body)
		}
	}
}

func TestReplaceGeneratedSectionReplacesExistingBlock(t *testing.T) {
	document := strings.Join([]string{
		"# Example",
		"",
		WrapGenerated("task-state", "old content"),
		"",
	}, "\n")

	updated, err := ReplaceGeneratedSection(document, "task-state", "new content")
	if err != nil {
		t.Fatalf("ReplaceGeneratedSection: %v", err)
	}
	if strings.Contains(updated, "old content") {
		t.Fatalf("expected old content to be removed: %q", updated)
	}
	if !strings.Contains(updated, "new content") {
		t.Fatalf("expected new content in %q", updated)
	}
}

func TestReplaceGeneratedSectionAppendsMissingBlock(t *testing.T) {
	updated, err := ReplaceGeneratedSection("# Example\n", "linked-tasks", "- `T-1`")
	if err != nil {
		t.Fatalf("ReplaceGeneratedSection: %v", err)
	}
	if !strings.Contains(updated, GeneratedStart("linked-tasks")) {
		t.Fatalf("expected generated block in %q", updated)
	}
}

func TestReplaceGeneratedSectionRejectsMalformedBlock(t *testing.T) {
	_, err := ReplaceGeneratedSection(GeneratedStart("task-state")+"\nmissing end", "task-state", "value")
	if err == nil {
		t.Fatalf("expected malformed block error")
	}
}

func TestWritePlanAndTaskDocs(t *testing.T) {
	repoRoot := t.TempDir()

	planPath, err := WritePlanDoc(Plan{
		Title:   "Native Backend V2",
		Ref:     "native-backend-v2",
		Status:  "draft",
		DocPath: "docs/plans/native-backend-v2.md",
	}, repoRoot, false)
	if err != nil {
		t.Fatalf("WritePlanDoc: %v", err)
	}
	if _, err := os.Stat(planPath); err != nil {
		t.Fatalf("expected plan doc: %v", err)
	}

	taskPath, err := WriteTaskDoc(Task{
		Title:       "Define task doc format",
		Ref:         "T-001",
		Status:      "pending",
		ExecState:   "queued",
		PlanRef:     "native-backend-v2",
		PlanDocPath: "docs/plans/native-backend-v2.md",
		DocPath:     "docs/tasks/T-001-define-task-doc-format.md",
	}, repoRoot, false)
	if err != nil {
		t.Fatalf("WriteTaskDoc: %v", err)
	}
	if _, err := os.Stat(taskPath); err != nil {
		t.Fatalf("expected task doc: %v", err)
	}
	if filepath.Base(taskPath) != "T-001-define-task-doc-format.md" {
		t.Fatalf("unexpected task doc path %q", taskPath)
	}
}
