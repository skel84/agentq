package github

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/skel84/agentq/internal/config"
	"github.com/skel84/agentq/internal/planner"
	"github.com/skel84/agentq/internal/taskwarrior"
)

type Runner func(args ...string) (string, error)

type Client struct {
	Config     config.GitHubConfig
	run        Runner
	labelCache map[string]struct{}
}

func NewClient(cfg config.GitHubConfig) *Client {
	client := &Client{Config: cfg}
	client.run = client.defaultRun
	return client
}

func (c *Client) defaultRun(args ...string) (string, error) {
	command := exec.Command("gh", args...)
	output, err := command.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err != nil {
		if text == "" {
			return "", err
		}
		return "", errors.New(text)
	}
	return string(output), nil
}

func (c *Client) ListItems() ([]planner.RemoteItem, error) {
	output, err := c.run(
		"issue",
		"list",
		"--repo",
		c.Config.Repo,
		"--limit",
		fmt.Sprintf("%d", c.Config.Limit),
		"--state",
		c.Config.State,
		"--json",
		"number,title,url,state,updatedAt,labels,assignees,milestone",
	)
	if err != nil {
		return nil, err
	}
	var payload []githubIssue
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		return nil, err
	}
	items := make([]planner.RemoteItem, 0, len(payload))
	for _, issue := range payload {
		item, include, err := c.issueToRemoteItem(issue)
		if err != nil {
			return nil, err
		}
		if include {
			items = append(items, item)
		}
	}
	return items, nil
}

func (c *Client) CreateFromDraft(task taskwarrior.Task) (planner.RemoteItem, error) {
	args := []string{
		"issue",
		"create",
		"--repo",
		c.Config.Repo,
		"--title",
		task.Description,
		"--body",
		c.draftBody(task),
	}
	if c.Config.ReadyLabel != "" {
		exists, err := c.labelExists(c.Config.ReadyLabel)
		if err != nil {
			return planner.RemoteItem{}, err
		}
		if exists {
			args = append(args, "--label", c.Config.ReadyLabel)
		}
	}
	if task.Milestone() != "" {
		args = append(args, "--milestone", task.Milestone())
	}
	output, err := c.run(args...)
	if err != nil {
		return planner.RemoteItem{}, err
	}
	url := strings.TrimSpace(output)
	if url == "" {
		return planner.RemoteItem{}, fmt.Errorf("gh issue create returned no issue URL")
	}
	return c.viewCreatedIssue(url)
}

func (c *Client) TransitionActive(task taskwarrior.Task) error {
	repo, number, err := planner.ParseGitHubRemoteKey(task.RemoteKey())
	if err != nil {
		return err
	}
	args := []string{
		"issue",
		"edit",
		fmt.Sprintf("%d", number),
		"--repo",
		repo,
		"--add-label",
		c.Config.ActiveLabel,
	}
	if c.Config.ReadyLabel != "" {
		args = append(args, "--remove-label", c.Config.ReadyLabel)
	}
	if c.Config.BlockedLabel != "" {
		args = append(args, "--remove-label", c.Config.BlockedLabel)
	}
	_, err = c.run(args...)
	return err
}

func (c *Client) TransitionBlocked(task taskwarrior.Task) error {
	repo, number, err := planner.ParseGitHubRemoteKey(task.RemoteKey())
	if err != nil {
		return err
	}
	args := []string{
		"issue",
		"edit",
		fmt.Sprintf("%d", number),
		"--repo",
		repo,
		"--add-label",
		c.Config.BlockedLabel,
	}
	if c.Config.ReadyLabel != "" {
		args = append(args, "--remove-label", c.Config.ReadyLabel)
	}
	if c.Config.ActiveLabel != "" {
		args = append(args, "--remove-label", c.Config.ActiveLabel)
	}
	_, err = c.run(args...)
	return err
}

func (c *Client) EnsurePRComment(task taskwarrior.Task) (bool, error) {
	if strings.TrimSpace(task.PRURL()) == "" {
		return false, nil
	}
	repo, number, err := planner.ParseGitHubRemoteKey(task.RemoteKey())
	if err != nil {
		return false, err
	}
	output, err := c.run(
		"issue",
		"view",
		fmt.Sprintf("%d", number),
		"--repo",
		repo,
		"--json",
		"comments",
	)
	if err != nil {
		return false, err
	}
	var payload struct {
		Comments []struct {
			Body string `json:"body"`
		} `json:"comments"`
	}
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		return false, err
	}
	for _, comment := range payload.Comments {
		if strings.Contains(comment.Body, task.PRURL()) {
			return false, nil
		}
	}
	_, err = c.run(
		"issue",
		"comment",
		fmt.Sprintf("%d", number),
		"--repo",
		repo,
		"--body",
		"PR opened: "+task.PRURL(),
	)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (c *Client) EnsureClosed(task taskwarrior.Task) (bool, error) {
	repo, number, err := planner.ParseGitHubRemoteKey(task.RemoteKey())
	if err != nil {
		return false, err
	}
	output, err := c.run(
		"issue",
		"view",
		fmt.Sprintf("%d", number),
		"--repo",
		repo,
		"--json",
		"state",
	)
	if err != nil {
		return false, err
	}
	var payload struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(output), &payload); err != nil {
		return false, err
	}
	if strings.EqualFold(payload.State, "closed") {
		return false, nil
	}
	_, err = c.run(
		"issue",
		"close",
		fmt.Sprintf("%d", number),
		"--repo",
		repo,
		"--comment",
		"Completed locally and pushed by AgentQ.",
	)
	if err != nil {
		return false, err
	}
	return true, nil
}

type githubIssue struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	State     string `json:"state"`
	UpdatedAt string `json:"updatedAt"`
	Labels    []struct {
		Name string `json:"name"`
	} `json:"labels"`
	Assignees []struct {
		Login string `json:"login"`
	} `json:"assignees"`
	Milestone *struct {
		Title string `json:"title"`
	} `json:"milestone"`
}

func (c *Client) issueToRemoteItem(issue githubIssue) (planner.RemoteItem, bool, error) {
	labels := make([]string, 0, len(issue.Labels))
	labelSet := map[string]struct{}{}
	for _, label := range issue.Labels {
		if strings.TrimSpace(label.Name) == "" {
			continue
		}
		labels = append(labels, label.Name)
		labelSet[label.Name] = struct{}{}
	}
	if len(c.Config.IncludeLabels) > 0 {
		for _, label := range c.Config.IncludeLabels {
			if _, ok := labelSet[label]; !ok {
				return planner.RemoteItem{}, false, nil
			}
		}
	}
	for _, label := range c.Config.ExcludeLabels {
		if _, ok := labelSet[label]; ok {
			return planner.RemoteItem{}, false, nil
		}
	}
	updatedAt, err := planner.ParseISODate(issue.UpdatedAt)
	if err != nil {
		return planner.RemoteItem{}, false, err
	}
	assignee := ""
	if len(issue.Assignees) > 0 {
		assignee = issue.Assignees[0].Login
	}
	milestone := ""
	if issue.Milestone != nil {
		milestone = issue.Milestone.Title
	}
	remoteStatus := "ready"
	switch {
	case strings.EqualFold(issue.State, "closed"):
		remoteStatus = "done"
	case contains(labels, c.Config.BlockedLabel):
		remoteStatus = "blocked"
	case contains(labels, c.Config.ActiveLabel):
		remoteStatus = "active"
	}
	item := planner.RemoteItem{
		UID:          fmt.Sprintf("github:%s#%d", c.Config.Repo, issue.Number),
		Provider:     "github",
		RemoteKey:    fmt.Sprintf("%s#%d", c.Config.Repo, issue.Number),
		LocalProject: localProject(c.Config.Repo),
		Title:        issue.Title,
		URL:          issue.URL,
		RemoteStatus: remoteStatus,
		UpdatedAt:    updatedAt,
		Fingerprint: planner.FingerprintRemoteFields(map[string]any{
			"title":         issue.Title,
			"remote_status": remoteStatus,
			"labels":        strategicLabels(labels, c.Config.ReadyLabel, c.Config.ActiveLabel, c.Config.BlockedLabel),
			"assignee":      assignee,
			"project_name":  milestone,
			"url":           issue.URL,
		}),
		Labels:        labels,
		Assignee:      assignee,
		ProjectName:   milestone,
		MilestoneName: milestone,
	}
	return item, true, nil
}

func (c *Client) draftBody(task taskwarrior.Task) string {
	sections := []string{"Published from a local AgentQ draft task."}

	var planningLines []string
	if task.DocPath() != "" {
		planningLines = append(planningLines, fmt.Sprintf("- Planning doc: `%s`", task.DocPath()))
	}
	if task.DocType() != "" {
		planningLines = append(planningLines, fmt.Sprintf("- Doc type: `%s`", task.DocType()))
	}
	if task.DocStatus() != "" {
		planningLines = append(planningLines, fmt.Sprintf("- Doc status: `%s`", task.DocStatus()))
	}
	if task.Milestone() != "" {
		planningLines = append(planningLines, fmt.Sprintf("- Milestone: `%s`", task.Milestone()))
	}
	if len(planningLines) > 0 {
		sections = append(sections, "## Planning Metadata\n"+strings.Join(planningLines, "\n"))
	}

	var notes []string
	for _, annotation := range task.Annotations {
		if strings.TrimSpace(annotation.Description) != "" {
			notes = append(notes, "- "+strings.TrimSpace(annotation.Description))
		}
	}
	if len(notes) > 0 {
		sections = append(sections, "## Local Notes\n"+strings.Join(notes, "\n"))
	}
	return strings.Join(sections, "\n\n")
}

func (c *Client) viewCreatedIssue(url string) (planner.RemoteItem, error) {
	output, err := c.run(
		"issue",
		"view",
		url,
		"--repo",
		c.Config.Repo,
		"--json",
		"number,title,url,state,updatedAt,labels,assignees,milestone",
	)
	if err != nil {
		return planner.RemoteItem{}, err
	}
	var issue githubIssue
	if err := json.Unmarshal([]byte(output), &issue); err != nil {
		return planner.RemoteItem{}, err
	}
	item, _, err := c.issueToRemoteItem(issue)
	return item, err
}

func (c *Client) labelExists(label string) (bool, error) {
	if c.labelCache == nil {
		output, err := c.run(
			"label",
			"list",
			"--repo",
			c.Config.Repo,
			"--limit",
			"200",
			"--json",
			"name",
		)
		if err != nil {
			return false, err
		}
		var payload []struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal([]byte(output), &payload); err != nil {
			return false, err
		}
		c.labelCache = map[string]struct{}{}
		for _, label := range payload {
			if strings.TrimSpace(label.Name) != "" {
				c.labelCache[label.Name] = struct{}{}
			}
		}
	}
	_, ok := c.labelCache[label]
	return ok, nil
}

func strategicLabels(labels []string, readyLabel, activeLabel, blockedLabel string) []string {
	values := []string{}
	for _, label := range labels {
		switch label {
		case readyLabel, activeLabel, blockedLabel:
			values = append(values, label)
		}
	}
	return values
}

func localProject(repo string) string {
	parts := strings.Split(repo, "/")
	return parts[len(parts)-1]
}

func contains(values []string, target string) bool {
	if strings.TrimSpace(target) == "" {
		return false
	}
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
