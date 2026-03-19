package native

import (
	"fmt"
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

func emptyOrUnknown(value string) string {
	if strings.TrimSpace(value) == "" {
		return "unknown"
	}
	return value
}
