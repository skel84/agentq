package taskgraph

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/skel84/agentq/internal/taskwarrior"
)

var nonNodeChars = regexp.MustCompile(`[^A-Za-z0-9_]+`)

func refSortKey(ref string) (int, string) {
	if value, err := strconv.Atoi(ref); err == nil {
		return 0, fmt.Sprintf("%09d", value)
	}
	return 1, ref
}

func sortTasks(tasks []taskwarrior.Task) {
	slices.SortFunc(tasks, func(a, b taskwarrior.Task) int {
		ak, av := refSortKey(a.Ref())
		bk, bv := refSortKey(b.Ref())
		switch {
		case ak < bk:
			return -1
		case ak > bk:
			return 1
		case av < bv:
			return -1
		case av > bv:
			return 1
		default:
			return 0
		}
	})
}

func nodeID(task taskwarrior.Task) string {
	ref := task.Ref()
	if _, err := strconv.Atoi(ref); err == nil {
		return "T" + ref
	}
	value := strings.Trim(nonNodeChars.ReplaceAllString(ref, "_"), "_")
	if value == "" {
		value = strings.ReplaceAll(task.UUID, "-", "_")
	}
	return "T_" + value
}

func nodeLabel(task taskwarrior.Task) string {
	return strings.ReplaceAll(strings.TrimSpace(task.Ref()+" "+task.Description), `"`, `'`)
}

func RenderMarkdown(tasks []taskwarrior.Task, includeCompleted bool) string {
	sortTasks(tasks)
	visible := make([]taskwarrior.Task, 0, len(tasks))
	visibleByUUID := map[string]taskwarrior.Task{}
	allByUUID := map[string]taskwarrior.Task{}

	for _, task := range tasks {
		allByUUID[task.UUID] = task
		if includeCompleted || task.Status != "completed" {
			visible = append(visible, task)
			visibleByUUID[task.UUID] = task
		}
	}

	lines := []string{
		"# Task Dependency Graph",
		"",
		"Generated from local AgentQ tasks.",
		"",
		"```mermaid",
		"flowchart TD",
	}

	if len(visible) == 0 {
		lines = append(lines, `  Empty["No open AgentQ tasks"]`)
	} else {
		for _, task := range visible {
			lines = append(lines, fmt.Sprintf(`  %s["%s"]`, nodeID(task), nodeLabel(task)))
		}

		edges := []string{}
		for _, task := range visible {
			for _, dep := range task.Depends {
				dependency, ok := visibleByUUID[dep]
				if !ok {
					continue
				}
				edges = append(edges, fmt.Sprintf("  %s --> %s", nodeID(dependency), nodeID(task)))
			}
		}
		if len(edges) > 0 {
			lines = append(lines, "")
			lines = append(lines, edges...)
		}
	}

	lines = append(lines, "```", "", "## Tasks", "")
	if len(visible) == 0 {
		lines = append(lines, "- No open AgentQ tasks.")
	} else {
		for _, task := range visible {
			depRefs := []string{}
			for _, dep := range task.Depends {
				if dependency, ok := allByUUID[dep]; ok {
					depRefs = append(depRefs, dependency.Ref())
				}
			}
			slices.SortFunc(depRefs, func(a, b string) int {
				ak, av := refSortKey(a)
				bk, bv := refSortKey(b)
				switch {
				case ak < bk:
					return -1
				case ak > bk:
					return 1
				case av < bv:
					return -1
				case av > bv:
					return 1
				default:
					return 0
				}
			})
			depText := "-"
			if len(depRefs) > 0 {
				depText = strings.Join(depRefs, ", ")
			}
			lines = append(
				lines,
				fmt.Sprintf(
					"- `%s` `%s` `%s` %s (depends: %s)",
					task.Ref(),
					task.Status,
					emptyOrDash(task.ExecState()),
					task.Description,
					depText,
				),
			)
		}
	}
	lines = append(lines, "")
	return strings.Join(lines, "\n")
}

func WriteMarkdown(tasks []taskwarrior.Task, repoRoot, outputPath string, includeCompleted bool) (string, error) {
	target := outputPath
	if target == "" {
		target = "docs/plans/task-dependency-graph.md"
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(repoRoot, target)
	}
	target = filepath.Clean(target)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(target, []byte(RenderMarkdown(tasks, includeCompleted)), 0o644); err != nil {
		return "", err
	}
	return target, nil
}

func emptyOrDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}
