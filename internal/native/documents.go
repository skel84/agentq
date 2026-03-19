package native

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type TaskDoc struct {
	Title       string
	Ref         string
	Status      string
	ExecState   string
	Provider    string
	RemoteKey   string
	PlanRef     string
	PlanDocPath string
}

type PlanDoc struct {
	Title  string
	Ref    string
	Status string
}

func GeneratedStart(section string) string {
	return fmt.Sprintf("<!-- agentq:generated:start section=%s -->", section)
}

func GeneratedEnd(section string) string {
	return fmt.Sprintf("<!-- agentq:generated:end section=%s -->", section)
}

func WrapGenerated(section, body string) string {
	body = strings.TrimRight(body, "\n")
	return strings.Join([]string{
		GeneratedStart(section),
		body,
		GeneratedEnd(section),
	}, "\n")
}

func ReplaceGeneratedSection(document, section, body string) (string, error) {
	start := GeneratedStart(section)
	end := GeneratedEnd(section)
	startIndex := strings.Index(document, start)
	endIndex := strings.Index(document, end)

	block := WrapGenerated(section, body)

	switch {
	case startIndex == -1 && endIndex == -1:
		if strings.TrimSpace(document) == "" {
			return block + "\n", nil
		}
		return strings.TrimRight(document, "\n") + "\n\n" + block + "\n", nil
	case startIndex == -1 || endIndex == -1 || endIndex < startIndex:
		return "", fmt.Errorf("malformed generated block for section %s", section)
	default:
		endIndex += len(end)
		return document[:startIndex] + block + document[endIndex:], nil
	}
}

func RenderTaskDoc(doc TaskDoc) string {
	lines := []string{
		fmt.Sprintf("# %s", doc.Title),
		"",
		"## Metadata",
		fmt.Sprintf("- Task ref: `%s`", doc.Ref),
		fmt.Sprintf("- Status: `%s`", emptyOrUnknown(doc.Status)),
		fmt.Sprintf("- Exec state: `%s`", emptyOrUnknown(doc.ExecState)),
	}
	if doc.Provider != "" {
		lines = append(lines, fmt.Sprintf("- Provider: `%s`", doc.Provider))
	}
	if doc.RemoteKey != "" {
		lines = append(lines, fmt.Sprintf("- Remote key: `%s`", doc.RemoteKey))
	}
	if doc.PlanRef != "" {
		lines = append(lines, fmt.Sprintf("- Plan ref: `%s`", doc.PlanRef))
	}
	if doc.PlanDocPath != "" {
		lines = append(lines, fmt.Sprintf("- Plan doc: `%s`", doc.PlanDocPath))
	}
	lines = append(
		lines,
		"",
		"## Intent",
		"",
		"## Notes",
		"",
		"## Generated State",
		WrapGenerated("task-state", "Current state not captured yet."),
		"",
		"## Git Snapshot",
		WrapGenerated("git-snapshot", "No git metadata captured yet."),
		"",
	)
	return strings.Join(lines, "\n")
}

func RenderPlanDoc(doc PlanDoc) string {
	lines := []string{
		fmt.Sprintf("# %s", doc.Title),
		"",
		"## Metadata",
		fmt.Sprintf("- Plan ref: `%s`", doc.Ref),
		fmt.Sprintf("- Status: `%s`", emptyOrUnknown(doc.Status)),
		"",
		"## Context",
		"",
		"## Goals",
		"",
		"## Non-Goals",
		"",
		"## Proposed Design",
		"",
		"## Open Questions",
		"",
		"## Generated Summary",
		WrapGenerated("plan-summary", "No generated summary yet."),
		"",
		"## Linked Tasks",
		WrapGenerated("linked-tasks", "No linked tasks yet."),
		"",
	}
	return strings.Join(lines, "\n")
}

func WriteTaskDoc(task Task, repoRoot string, force bool) (string, error) {
	target, err := resolveDocPath(repoRoot, task.DocPath)
	if err != nil {
		return "", err
	}
	if err := writeDoc(target, RenderTaskDoc(TaskDoc{
		Title:       task.Title,
		Ref:         task.Ref,
		Status:      task.Status,
		ExecState:   task.ExecState,
		Provider:    task.Provider,
		RemoteKey:   task.RemoteKey,
		PlanRef:     task.PlanRef,
		PlanDocPath: task.PlanDocPath,
	}), force); err != nil {
		return "", err
	}
	return target, nil
}

func WritePlanDoc(plan Plan, repoRoot string, force bool) (string, error) {
	target, err := resolveDocPath(repoRoot, plan.DocPath)
	if err != nil {
		return "", err
	}
	if err := writeDoc(target, RenderPlanDoc(PlanDoc{
		Title:  plan.Title,
		Ref:    plan.Ref,
		Status: plan.Status,
	}), force); err != nil {
		return "", err
	}
	return target, nil
}

func emptyOrUnknown(value string) string {
	if strings.TrimSpace(value) == "" {
		return "unknown"
	}
	return value
}

func resolveDocPath(repoRoot, docPath string) (string, error) {
	if filepath.IsAbs(docPath) {
		return "", fmt.Errorf("doc path must be relative to the repo root")
	}
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		return "", err
	}
	target := filepath.Clean(filepath.Join(root, docPath))
	relative, err := filepath.Rel(root, target)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(relative, "..") {
		return "", fmt.Errorf("doc path must stay inside the repo root")
	}
	return target, nil
}

func writeDoc(target, body string, force bool) error {
	if !force {
		if _, err := os.Stat(target); err == nil {
			return fmt.Errorf("doc already exists: %s", target)
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, []byte(body), 0o644)
}
