package documents

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/skel84/agentq/internal/taskwarrior"
)

func makeTask() taskwarrior.Task {
	return taskwarrior.Task{
		ID:              1,
		UUID:            "uuid-1",
		Description:     "Plan doc metadata",
		Project:         "agentq",
		AgentQMode:      "draft",
		AgentQProvider:  "github",
		AgentQDocPath:   "docs/plans/plan-doc-metadata.md",
		AgentQDocType:   "design",
		AgentQDocStatus: "draft",
		AgentQMilestone: "Bootstrap",
		Annotations: []taskwarrior.Annotation{
			{Description: "Keep one primary planning doc per task."},
		},
	}
}

func TestRenderDocTemplateIncludesMetadata(t *testing.T) {
	body := RenderDocTemplate(makeTask())
	if !strings.Contains(body, "# Plan doc metadata") {
		t.Fatalf("missing title: %q", body)
	}
	if !strings.Contains(body, "- Task ref: `1`") {
		t.Fatalf("missing task ref: %q", body)
	}
	if !strings.Contains(body, "- Doc type: `design`") {
		t.Fatalf("missing doc type: %q", body)
	}
}

func TestInitDocWritesRelativeFile(t *testing.T) {
	task := makeTask()
	repoRoot := t.TempDir()

	path, err := InitDoc(task, repoRoot, false)
	if err != nil {
		t.Fatalf("init doc: %v", err)
	}

	expected := filepath.Join(repoRoot, "docs/plans/plan-doc-metadata.md")
	if path != expected {
		t.Fatalf("expected %q, got %q", expected, path)
	}
}
