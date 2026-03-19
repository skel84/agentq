package taskgraph

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/skel84/agentq/internal/taskwarrior"
)

func makeTask(ref, uuid, description string, depends ...string) taskwarrior.Task {
	id := 0
	if value, err := strconv.Atoi(ref); err == nil {
		id = value
	}
	return taskwarrior.Task{
		ID:              id,
		UUID:            uuid,
		Description:     description,
		Status:          "pending",
		AgentQExecState: "queued",
		AgentQLocalRef:  ref,
		Depends:         depends,
	}
}

func TestRenderMarkdownIncludesNodesAndEdges(t *testing.T) {
	task1 := taskwarrior.Task{ID: 1, AgentQLocalRef: "1", UUID: "uuid-1", Description: "Impact", Status: "pending", AgentQExecState: "queued"}
	task2 := taskwarrior.Task{ID: 2, AgentQLocalRef: "2", UUID: "uuid-2", Description: "Lint", Status: "pending", AgentQExecState: "queued"}
	task4 := taskwarrior.Task{ID: 4, AgentQLocalRef: "4", UUID: "uuid-4", Description: "Enrich", Status: "pending", AgentQExecState: "queued", Depends: []string{"uuid-1"}}
	task5 := taskwarrior.Task{ID: 5, AgentQLocalRef: "5", UUID: "uuid-5", Description: "Split", Status: "pending", AgentQExecState: "queued", Depends: []string{"uuid-2", "uuid-4"}}

	body := RenderMarkdown([]taskwarrior.Task{task5, task4, task2, task1}, false)

	for _, expected := range []string{
		`T1["1 Impact"]`,
		`T2["2 Lint"]`,
		`T4["4 Enrich"]`,
		`T5["5 Split"]`,
		`T1 --> T4`,
		`T2 --> T5`,
		`T4 --> T5`,
		"`5` `pending` `queued` Split (depends: 2, 4)",
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("missing %q in %q", expected, body)
		}
	}
}

func TestWriteMarkdownWritesDefaultPath(t *testing.T) {
	task := taskwarrior.Task{
		ID:              1,
		AgentQLocalRef:  "1",
		UUID:            "uuid-1",
		Description:     "Impact",
		Status:          "pending",
		AgentQExecState: "queued",
	}
	repoRoot := t.TempDir()

	path, err := WriteMarkdown([]taskwarrior.Task{task}, repoRoot, "", false)
	if err != nil {
		t.Fatalf("write markdown: %v", err)
	}
	expected := filepath.Join(repoRoot, "docs/plans/task-dependency-graph.md")
	if path != expected {
		t.Fatalf("expected %q, got %q", expected, path)
	}
}
