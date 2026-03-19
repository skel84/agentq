package github

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/skel84/agentq/internal/config"
	"github.com/skel84/agentq/internal/taskwarrior"
)

func TestIssueToRemoteItemMapsStatusAndMilestone(t *testing.T) {
	client := NewClient(config.GitHubConfig{
		Repo:         "skel84/agentq",
		ReadyLabel:   "agent-ready",
		ActiveLabel:  "agent-active",
		BlockedLabel: "agent-blocked",
	})

	item, include, err := client.issueToRemoteItem(githubIssue{
		Number:    42,
		Title:     "Port sync pull",
		URL:       "https://github.com/skel84/agentq/issues/42",
		State:     "OPEN",
		UpdatedAt: "2026-03-19T08:00:00Z",
		Labels: []struct {
			Name string `json:"name"`
		}{
			{Name: "agent-active"},
			{Name: "planning"},
		},
		Milestone: &struct {
			Title string `json:"title"`
		}{Title: "Go Rewrite"},
	})
	if err != nil {
		t.Fatalf("issueToRemoteItem: %v", err)
	}
	if !include {
		t.Fatalf("expected item to be included")
	}
	if item.RemoteStatus != "active" {
		t.Fatalf("expected active status, got %q", item.RemoteStatus)
	}
	if item.LocalProject != "agentq" {
		t.Fatalf("expected local project agentq, got %q", item.LocalProject)
	}
	if item.MilestoneName != "Go Rewrite" {
		t.Fatalf("expected milestone to round-trip, got %q", item.MilestoneName)
	}
	if item.Fingerprint == "" {
		t.Fatalf("expected fingerprint to be populated")
	}
}

func TestCreateFromDraftUsesReadyLabelAndPlanningMetadata(t *testing.T) {
	client := NewClient(config.GitHubConfig{
		Repo:         "skel84/agentq",
		ReadyLabel:   "agent-ready",
		ActiveLabel:  "agent-active",
		BlockedLabel: "agent-blocked",
	})
	calls := [][]string{}
	client.run = func(args ...string) (string, error) {
		calls = append(calls, append([]string(nil), args...))
		switch {
		case len(args) >= 2 && args[0] == "label" && args[1] == "list":
			return `[{"name":"agent-ready"}]`, nil
		case len(args) >= 2 && args[0] == "issue" && args[1] == "create":
			return "https://github.com/skel84/agentq/issues/99\n", nil
		case len(args) >= 2 && args[0] == "issue" && args[1] == "view":
			payload, _ := json.Marshal(githubIssue{
				Number:    99,
				Title:     "Port sync pull",
				URL:       "https://github.com/skel84/agentq/issues/99",
				State:     "OPEN",
				UpdatedAt: "2026-03-19T08:00:00Z",
				Labels: []struct {
					Name string `json:"name"`
				}{{Name: "agent-ready"}},
			})
			return string(payload), nil
		default:
			t.Fatalf("unexpected gh args: %v", args)
			return "", nil
		}
	}

	task := taskwarrior.Task{
		Description:     "Port sync pull",
		AgentQMilestone: "Go Rewrite",
		AgentQDocPath:   "docs/plans/port-sync-pull.md",
		AgentQDocType:   "design",
		AgentQDocStatus: "draft",
		Annotations: []taskwarrior.Annotation{
			{Description: "Investigate current Python behavior"},
		},
	}
	item, err := client.CreateFromDraft(task)
	if err != nil {
		t.Fatalf("CreateFromDraft: %v", err)
	}
	if item.RemoteKey != "skel84/agentq#99" {
		t.Fatalf("unexpected remote key %q", item.RemoteKey)
	}

	createCall := calls[1]
	joined := strings.Join(createCall, "\n")
	for _, expected := range []string{"--label", "agent-ready", "--milestone", "Go Rewrite", "docs/plans/port-sync-pull.md", "Investigate current Python behavior"} {
		if !strings.Contains(joined, expected) {
			t.Fatalf("expected %q in gh issue create args %q", expected, joined)
		}
	}
}

func TestEnsurePRCommentSkipsExistingLink(t *testing.T) {
	client := NewClient(config.GitHubConfig{Repo: "skel84/agentq"})
	client.run = func(args ...string) (string, error) {
		if len(args) >= 2 && args[0] == "issue" && args[1] == "view" {
			return `{"comments":[{"body":"PR opened: https://example.com/pr/123"}]}`, nil
		}
		t.Fatalf("unexpected gh args: %v", args)
		return "", nil
	}

	created, err := client.EnsurePRComment(taskwarrior.Task{
		AgentQRemoteKey: "skel84/agentq#12",
		AgentQPRURL:     "https://example.com/pr/123",
	})
	if err != nil {
		t.Fatalf("EnsurePRComment: %v", err)
	}
	if created {
		t.Fatalf("expected existing PR comment to be reused")
	}
}
