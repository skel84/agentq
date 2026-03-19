package documents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/skel84/agentq/internal/taskwarrior"
)

func ResolveDocPath(repoRoot, docPath string) (string, error) {
	if filepath.IsAbs(docPath) {
		return "", fmt.Errorf("agentq_doc_path must be relative to the repo root")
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
		return "", fmt.Errorf("agentq_doc_path must stay inside the repo root")
	}
	return target, nil
}

func RenderDocTemplate(task taskwarrior.Task) string {
	lines := []string{fmt.Sprintf("# %s", task.Description), "", "## Metadata"}
	lines = append(lines, fmt.Sprintf("- Task ref: `%s`", task.Ref()))
	lines = append(lines, fmt.Sprintf("- Task mode: `%s`", task.Mode()))
	if task.Provider() != "" {
		lines = append(lines, fmt.Sprintf("- Provider: `%s`", task.Provider()))
	}
	if task.Project != "" {
		lines = append(lines, fmt.Sprintf("- Project: `%s`", task.Project))
	}
	if task.Milestone() != "" {
		lines = append(lines, fmt.Sprintf("- Milestone: `%s`", task.Milestone()))
	}
	if task.DocType() != "" {
		lines = append(lines, fmt.Sprintf("- Doc type: `%s`", task.DocType()))
	}
	if task.DocStatus() != "" {
		lines = append(lines, fmt.Sprintf("- Doc status: `%s`", task.DocStatus()))
	}
	if task.RemoteKey() != "" {
		lines = append(lines, fmt.Sprintf("- Remote key: `%s`", task.RemoteKey()))
	}
	lines = append(lines, "", "## Context", "", "## Goals", "", "## Proposed Design", "")
	if len(task.Annotations) > 0 {
		lines = append(lines, "## Existing Notes", "")
		for _, annotation := range task.Annotations {
			if strings.TrimSpace(annotation.Description) != "" {
				lines = append(lines, "- "+strings.TrimSpace(annotation.Description))
			}
		}
		lines = append(lines, "")
	}
	lines = append(lines, "## Open Questions", "")
	return strings.Join(lines, "\n")
}

func InitDoc(task taskwarrior.Task, repoRoot string, force bool) (string, error) {
	if strings.TrimSpace(task.DocPath()) == "" {
		return "", fmt.Errorf("task %s has no agentq_doc_path metadata", task.Ref())
	}
	target, err := ResolveDocPath(repoRoot, task.DocPath())
	if err != nil {
		return "", err
	}
	if !force {
		if _, err := os.Stat(target); err == nil {
			return "", fmt.Errorf("doc already exists: %s", target)
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(target, []byte(RenderDocTemplate(task)), 0o644); err != nil {
		return "", err
	}
	return target, nil
}
