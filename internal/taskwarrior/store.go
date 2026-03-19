package taskwarrior

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/skel84/agentq/internal/config"
	"github.com/skel84/agentq/internal/planner"
)

var pushFlagOrder = []string{"start", "block", "pr", "done"}

type Annotation struct {
	Description string `json:"description"`
}

type Task struct {
	ID                  int          `json:"id"`
	UUID                string       `json:"uuid"`
	Description         string       `json:"description"`
	Status              string       `json:"status"`
	Project             string       `json:"project"`
	AgentQUID           string       `json:"agentq_uid"`
	AgentQLocalRef      string       `json:"agentq_local_ref"`
	AgentQRemoteKey     string       `json:"agentq_remote_key"`
	AgentQRemoteURL     string       `json:"agentq_remote_url"`
	AgentQRemoteStatus  string       `json:"agentq_remote_status"`
	AgentQRemoteUpdated string       `json:"agentq_remote_updated"`
	AgentQFingerprint   string       `json:"agentq_fingerprint"`
	AgentQProvider      string       `json:"agentq_provider"`
	AgentQMilestone     string       `json:"agentq_milestone"`
	AgentQDocPath       string       `json:"agentq_doc_path"`
	AgentQDocType       string       `json:"agentq_doc_type"`
	AgentQDocStatus     string       `json:"agentq_doc_status"`
	AgentQMode          string       `json:"agentq_mode"`
	AgentQExecState     string       `json:"agentq_exec_state"`
	AgentQPushFlags     string       `json:"agentq_push_flags"`
	AgentQAgentID       string       `json:"agentq_agent_id"`
	AgentQBranch        string       `json:"agentq_branch"`
	AgentQPRURL         string       `json:"agentq_pr_url"`
	AgentQLastError     string       `json:"agentq_last_error"`
	Depends             []string     `json:"depends"`
	Annotations         []Annotation `json:"annotations"`
}

type Row struct {
	Ref         string
	Provider    string
	Mode        string
	Status      string
	ExecState   string
	Project     string
	Milestone   string
	DocStatus   string
	DocPath     string
	Description string
	Dirty       string
}

type Store struct {
	Config config.TaskwarriorConfig
}

func NewStore(cfg config.TaskwarriorConfig) Store {
	return Store{Config: cfg}
}

func (t Task) Ref() string {
	switch {
	case t.AgentQUID != "":
		return t.AgentQUID
	case t.AgentQLocalRef != "":
		return t.AgentQLocalRef
	case t.ID != 0:
		return strconv.Itoa(t.ID)
	default:
		return t.UUID
	}
}

func (t Task) Provider() string {
	return t.AgentQProvider
}

func (t Task) Mode() string {
	return t.AgentQMode
}

func (t Task) ExecState() string {
	return t.AgentQExecState
}

func (t Task) Milestone() string {
	return t.AgentQMilestone
}

func (t Task) DocPath() string {
	return t.AgentQDocPath
}

func (t Task) DocType() string {
	return t.AgentQDocType
}

func (t Task) DocStatus() string {
	return t.AgentQDocStatus
}

func (t Task) PRURL() string {
	return t.AgentQPRURL
}

func (t Task) RemoteKey() string {
	return t.AgentQRemoteKey
}

func (t Task) UID() string {
	return t.AgentQUID
}

func (t Task) PushFlags() []string {
	if strings.TrimSpace(t.AgentQPushFlags) == "" {
		return nil
	}
	parts := strings.Split(t.AgentQPushFlags, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			values = append(values, part)
		}
	}
	return values
}

func (s Store) baseCommand() []string {
	args := make([]string, 0, len(s.Config.Command)+len(s.Config.ExtraArgs))
	args = append(args, s.Config.Command...)
	args = append(args, s.Config.ExtraArgs...)
	return args
}

func (s Store) run(args ...string) (string, error) {
	command := exec.Command(s.Config.Command[0], append(s.baseCommand()[1:], args...)...)
	command.Dir = s.Config.Workdir
	output, err := command.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err != nil {
		if strings.Contains(text, "No Taskfile found") {
			return "", fmt.Errorf("configured task command is not Taskwarrior")
		}
		if text == "" {
			return "", err
		}
		return "", errors.New(text)
	}
	return string(output), nil
}

func (s Store) loadAgentQTasks() ([]Task, error) {
	output, err := s.run("status.any:", "+"+s.Config.AgentTag, "export")
	if err != nil {
		return nil, err
	}
	var raw []Task
	if err := json.Unmarshal([]byte(output), &raw); err != nil {
		return nil, err
	}
	tasks := make([]Task, 0, len(raw))
	for _, task := range raw {
		if strings.TrimSpace(task.Status) == "deleted" {
			continue
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (s Store) buildLocalRef(task Task) string {
	if task.ID != 0 {
		return strconv.Itoa(task.ID)
	}
	if task.UUID == "" {
		return ""
	}
	parts := strings.SplitN(task.UUID, "-", 2)
	return parts[0]
}

func (s Store) backfillLocalRefs(tasks []Task) (bool, error) {
	updated := false
	for _, task := range tasks {
		if task.AgentQUID != "" || task.AgentQLocalRef != "" {
			continue
		}
		localRef := s.buildLocalRef(task)
		if localRef == "" {
			continue
		}
		if _, err := s.run(task.UUID, "modify", "agentq_local_ref:"+localRef); err != nil {
			return false, err
		}
		updated = true
	}
	return updated, nil
}

func (s Store) ListAgentQTasks() ([]Task, error) {
	tasks, err := s.loadAgentQTasks()
	if err != nil {
		return nil, err
	}
	updated, err := s.backfillLocalRefs(tasks)
	if err != nil {
		return nil, err
	}
	if updated {
		return s.loadAgentQTasks()
	}
	return tasks, nil
}

func (s Store) GetByUID(uid string) (*Task, error) {
	tasks, err := s.ListAgentQTasks()
	if err != nil {
		return nil, err
	}
	for _, task := range tasks {
		if task.AgentQUID == uid {
			copy := task
			return &copy, nil
		}
	}
	return nil, nil
}

func (s Store) GetByRef(ref string) (*Task, error) {
	tasks, err := s.ListAgentQTasks()
	if err != nil {
		return nil, err
	}
	ref = strings.TrimSpace(ref)
	for _, task := range tasks {
		switch {
		case task.AgentQUID == ref:
			copy := task
			return &copy, nil
		case task.AgentQLocalRef == ref:
			copy := task
			return &copy, nil
		case task.UUID == ref:
			copy := task
			return &copy, nil
		case task.ID != 0 && strconv.Itoa(task.ID) == ref:
			copy := task
			return &copy, nil
		}
	}
	return nil, nil
}

func (s Store) RequireRef(ref string) (Task, error) {
	task, err := s.GetByRef(ref)
	if err != nil {
		return Task{}, err
	}
	if task == nil {
		return Task{}, fmt.Errorf("task not found: %s", ref)
	}
	return *task, nil
}

func (s Store) Require(uid string) (Task, error) {
	task, err := s.GetByUID(uid)
	if err != nil {
		return Task{}, err
	}
	if task == nil {
		return Task{}, fmt.Errorf("task not found: %s", uid)
	}
	return *task, nil
}

func mergePushFlags(existing string, newFlags ...string) string {
	flags := map[string]struct{}{}
	for _, part := range strings.Split(existing, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			flags[part] = struct{}{}
		}
	}
	for _, flag := range newFlags {
		if flag != "" {
			flags[flag] = struct{}{}
		}
	}
	ordered := make([]string, 0, len(pushFlagOrder))
	for _, flag := range pushFlagOrder {
		if _, ok := flags[flag]; ok {
			ordered = append(ordered, flag)
		}
	}
	return strings.Join(ordered, ",")
}

func (s Store) mergePushFlagsForTask(task Task, flags ...string) string {
	if task.AgentQMode == "draft" || task.AgentQUID == "" {
		return task.AgentQPushFlags
	}
	return mergePushFlags(task.AgentQPushFlags, flags...)
}

func (s Store) publishPushFlags(task Task) string {
	pushFlags := task.AgentQPushFlags
	switch {
	case task.AgentQExecState == "active":
		pushFlags = mergePushFlags(pushFlags, "start")
	case task.AgentQExecState == "blocked":
		pushFlags = mergePushFlags(pushFlags, "block")
	case task.AgentQExecState == "done" || task.Status == "completed":
		pushFlags = mergePushFlags(pushFlags, "done")
	}
	if strings.TrimSpace(task.AgentQPRURL) != "" {
		pushFlags = mergePushFlags(pushFlags, "pr")
	}
	return pushFlags
}

func (s Store) reloadTask(task Task) (Task, error) {
	return s.RequireRef(task.UUID)
}

func (s Store) SetStarted(ref, agent string) (Task, error) {
	task, err := s.RequireRef(ref)
	if err != nil {
		return Task{}, err
	}
	pushFlags := s.mergePushFlagsForTask(task, "start")
	if _, err := s.run(
		task.UUID,
		"modify",
		"start:now",
		"agentq_exec_state:active",
		"agentq_agent_id:"+agent,
		"agentq_push_flags:"+pushFlags,
	); err != nil {
		return Task{}, err
	}
	return s.reloadTask(task)
}

func (s Store) SetBlocked(ref, reason string) (Task, error) {
	task, err := s.RequireRef(ref)
	if err != nil {
		return Task{}, err
	}
	pushFlags := s.mergePushFlagsForTask(task, "block")
	if _, err := s.run(
		task.UUID,
		"modify",
		"agentq_exec_state:blocked",
		"agentq_block_reason:"+reason,
		"agentq_push_flags:"+pushFlags,
	); err != nil {
		return Task{}, err
	}
	if _, err := s.run(task.UUID, "annotate", reason); err != nil {
		return Task{}, err
	}
	return s.reloadTask(task)
}

func (s Store) SetPR(ref, url string) (Task, error) {
	task, err := s.RequireRef(ref)
	if err != nil {
		return Task{}, err
	}
	pushFlags := s.mergePushFlagsForTask(task, "pr")
	if _, err := s.run(
		task.UUID,
		"modify",
		"agentq_pr_url:"+url,
		"agentq_push_flags:"+pushFlags,
	); err != nil {
		return Task{}, err
	}
	return s.reloadTask(task)
}

func (s Store) SetDone(ref string) (Task, error) {
	task, err := s.RequireRef(ref)
	if err != nil {
		return Task{}, err
	}
	pushFlags := s.mergePushFlagsForTask(task, "done")
	if _, err := s.run(
		task.UUID,
		"modify",
		"agentq_exec_state:done",
		"agentq_push_flags:"+pushFlags,
	); err != nil {
		return Task{}, err
	}
	if _, err := s.run(task.UUID, "done"); err != nil {
		return Task{}, err
	}
	return s.reloadTask(task)
}

func (s Store) CreateFromRemote(item planner.RemoteItem) (Task, error) {
	args := []string{
		"add",
		"project:" + item.LocalProject,
		"+" + s.Config.AgentTag,
		"+" + item.Provider,
		"agentq_mode:tracked",
		"agentq_uid:" + item.UID,
		"agentq_provider:" + item.Provider,
		"agentq_remote_key:" + item.RemoteKey,
		"agentq_remote_url:" + item.URL,
		"agentq_remote_status:" + item.RemoteStatus,
		"agentq_remote_updated:" + FormatTaskwarriorDatetime(item.UpdatedAt),
		"agentq_fingerprint:" + item.Fingerprint,
		"agentq_exec_state:queued",
	}
	if strings.TrimSpace(item.MilestoneName) != "" {
		args = append(args, "agentq_milestone:"+item.MilestoneName)
	}
	args = append(args, "--", item.Title)
	if _, err := s.run(args...); err != nil {
		return Task{}, err
	}
	task, err := s.GetByUID(item.UID)
	if err != nil {
		return Task{}, err
	}
	if task == nil {
		return Task{}, fmt.Errorf("created task for %s, but could not reload it", item.UID)
	}
	return *task, nil
}

func (s Store) UpdateRemoteFields(task Task, item planner.RemoteItem) (Task, error) {
	args := []string{
		task.UUID,
		"modify",
		"description:" + item.Title,
		"project:" + item.LocalProject,
		"agentq_mode:tracked",
		"agentq_provider:" + item.Provider,
		"agentq_remote_key:" + item.RemoteKey,
		"agentq_remote_url:" + item.URL,
		"agentq_remote_status:" + item.RemoteStatus,
		"agentq_remote_updated:" + FormatTaskwarriorDatetime(item.UpdatedAt),
		"agentq_fingerprint:" + item.Fingerprint,
		"agentq_milestone:" + item.MilestoneName,
	}
	if _, err := s.run(args...); err != nil {
		return Task{}, err
	}
	updated, err := s.GetByUID(item.UID)
	if err != nil {
		return Task{}, err
	}
	if updated == nil {
		return Task{}, fmt.Errorf("task disappeared after update: %s", item.UID)
	}
	return *updated, nil
}

func (s Store) CompleteUpstreamClosed(uid string) (Task, error) {
	task, err := s.Require(uid)
	if err != nil {
		return Task{}, err
	}
	if task.Status == "completed" {
		return task, nil
	}
	if _, err := s.run(task.UUID, "modify", "agentq_exec_state:done"); err != nil {
		return Task{}, err
	}
	if _, err := s.run(task.UUID, "done"); err != nil {
		return Task{}, err
	}
	if _, err := s.run(task.UUID, "annotate", "Closed upstream"); err != nil {
		return Task{}, err
	}
	return s.Require(uid)
}

func (s Store) ClearPushState(uid string, remoteStatus string) (Task, error) {
	task, err := s.Require(uid)
	if err != nil {
		return Task{}, err
	}
	args := []string{
		task.UUID,
		"modify",
		"agentq_push_flags:",
		"agentq_last_pushed:" + FormatTaskwarriorDatetime(time.Now()),
		"agentq_last_error:",
	}
	if strings.TrimSpace(remoteStatus) != "" {
		args = append(args, "agentq_remote_status:"+remoteStatus)
	}
	if _, err := s.run(args...); err != nil {
		return Task{}, err
	}
	return s.Require(uid)
}

func (s Store) SetLastError(uid, message string) (Task, error) {
	task, err := s.Require(uid)
	if err != nil {
		return Task{}, err
	}
	if _, err := s.run(task.UUID, "modify", "agentq_last_error:"+message); err != nil {
		return Task{}, err
	}
	return s.Require(uid)
}

func (s Store) PromoteDraft(ref string, item planner.RemoteItem) (Task, error) {
	task, err := s.RequireRef(ref)
	if err != nil {
		return Task{}, err
	}
	args := []string{
		task.UUID,
		"modify",
		"agentq_mode:tracked",
		"agentq_uid:" + item.UID,
		"agentq_provider:" + item.Provider,
		"agentq_remote_key:" + item.RemoteKey,
		"agentq_remote_url:" + item.URL,
		"agentq_remote_status:" + item.RemoteStatus,
		"agentq_remote_updated:" + FormatTaskwarriorDatetime(item.UpdatedAt),
		"agentq_fingerprint:" + item.Fingerprint,
		"agentq_milestone:" + item.MilestoneName,
		"agentq_push_flags:" + s.publishPushFlags(task),
	}
	if _, err := s.run(args...); err != nil {
		return Task{}, err
	}
	updated, err := s.GetByUID(item.UID)
	if err != nil {
		return Task{}, err
	}
	if updated == nil {
		return Task{}, fmt.Errorf("draft was published but could not reload task: %s", item.UID)
	}
	return *updated, nil
}

func (s Store) Doctor() ([]string, error) {
	tasks, err := s.ListAgentQTasks()
	if err != nil {
		return nil, err
	}
	var issues []string
	seen := map[string]string{}
	for _, task := range tasks {
		if task.AgentQMode == "draft" {
			continue
		}
		if task.AgentQUID == "" {
			issues = append(issues, fmt.Sprintf("%s: missing agentq_uid", task.UUID))
		} else if seen[task.AgentQUID] != "" {
			issues = append(
				issues,
				fmt.Sprintf("%s: duplicate uid %s also on %s", task.UUID, task.AgentQUID, seen[task.AgentQUID]),
			)
		} else {
			seen[task.AgentQUID] = task.UUID
		}
		if task.AgentQRemoteKey == "" {
			issues = append(issues, fmt.Sprintf("%s: missing agentq_remote_key", task.UUID))
		}
		for _, flag := range task.PushFlags() {
			if !slices.Contains(pushFlagOrder, flag) {
				issues = append(issues, fmt.Sprintf("%s: invalid push flag %s", task.UUID, flag))
			}
		}
		if strings.TrimSpace(task.AgentQLastError) != "" {
			issues = append(issues, fmt.Sprintf("%s: last push error: %s", task.UUID, task.AgentQLastError))
		}
	}
	return issues, nil
}

func (s Store) ListRows() ([]Row, error) {
	tasks, err := s.ListAgentQTasks()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(tasks))
	for _, task := range tasks {
		rows = append(rows, Row{
			Ref:         task.Ref(),
			Provider:    task.Provider(),
			Mode:        task.Mode(),
			Status:      task.Status,
			ExecState:   task.ExecState(),
			Project:     task.Project,
			Milestone:   task.Milestone(),
			DocStatus:   task.DocStatus(),
			DocPath:     task.DocPath(),
			Description: task.Description,
			Dirty:       strings.Join(task.PushFlags(), ","),
		})
	}
	return rows, nil
}

func FormatTaskwarriorDatetime(value time.Time) string {
	return value.UTC().Format("20060102T150405Z")
}
