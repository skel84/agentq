package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, commandPath string) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "agentq.toml")
	body := `
[github]
repo = "skel84/agentq"

[taskwarrior]
command = ["` + commandPath + `"]
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func writeLinearConfig(t *testing.T, commandPath string) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "agentq.toml")
	body := `
[planner]
provider = "linear"

[taskwarrior]
command = ["` + commandPath + `"]
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func writeFakeTaskCommand(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "fake-task.sh")
	body := `#!/bin/sh
if [ "$1" = "status.any:" ] && [ "$2" = "+agentq" ] && [ "$3" = "export" ]; then
  cat <<'JSON'
[{"id":1,"uuid":"uuid-1","description":"Test draft task","status":"pending","project":"agentq","agentq_provider":"github","agentq_mode":"draft","agentq_exec_state":"queued","agentq_local_ref":"1","agentq_doc_status":"draft","agentq_doc_path":"docs/plans/test-draft-task.md"}]
JSON
  exit 0
fi
echo "unexpected args: $*" >&2
exit 1
`
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake task command: %v", err)
	}
	return path
}

func writeTrackedTaskCommand(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "tracked-task.sh")
	body := `#!/bin/sh
if [ "$1" = "status.any:" ] && [ "$2" = "+agentq" ] && [ "$3" = "export" ]; then
  cat <<'JSON'
[{"id":1,"uuid":"uuid-1","description":"Tracked task","status":"pending","project":"gpu_control_plane","agentq_provider":"github","agentq_mode":"tracked","agentq_exec_state":"active","agentq_uid":"github:skel84/gpu_control_plane#42","agentq_doc_status":"ready","agentq_doc_path":"docs/plans/tracked-task.md"}]
JSON
  exit 0
fi
echo "unexpected args: $*" >&2
exit 1
`
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write tracked task command: %v", err)
	}
	return path
}

func TestRunnerRootHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	runner := Runner{Stdout: &stdout, Stderr: &stderr}

	code := runner.Run([]string{"--help"})

	if code != 0 {
		t.Fatalf("unexpected code %d", code)
	}
	if !strings.Contains(stderr.String(), "usage: agentq") {
		t.Fatalf("expected root usage, got %q", stderr.String())
	}
}

func TestParseCommandAllowsRefBeforeFlags(t *testing.T) {
	command, err := parseCommand("init", []string{"--planner", "github", "--repo", "skel84/example", "--task-command", "/usr/bin/task"})
	if err != nil {
		t.Fatalf("parse init: %v", err)
	}
	if command.Name != "init" || command.Planner != "github" || command.Repo != "skel84/example" || command.TaskCommand != "/usr/bin/task" {
		t.Fatalf("unexpected init command: %#v", command)
	}

	command, err = parseCommand("start", []string{"1", "--agent", "francesco"})
	if err != nil {
		t.Fatalf("parse start: %v", err)
	}
	if command.Ref != "1" || command.Value != "francesco" {
		t.Fatalf("unexpected command: %#v", command)
	}

	command, err = parseCommand("doc", []string{"init", "1", "--force"})
	if err != nil {
		t.Fatalf("parse doc init: %v", err)
	}
	if command.Ref != "1" || !command.Force {
		t.Fatalf("unexpected command: %#v", command)
	}

	command, err = parseCommand("native", []string{"init"})
	if err != nil {
		t.Fatalf("parse native init: %v", err)
	}
	if command.Name != "native init" {
		t.Fatalf("unexpected command: %#v", command)
	}

	command, err = parseCommand("native", []string{"plan", "add", "native-backend-v2", "--title", "Native Backend V2"})
	if err != nil {
		t.Fatalf("parse native plan add: %v", err)
	}
	if command.Name != "native plan add" || command.Ref != "native-backend-v2" || command.Title != "Native Backend V2" {
		t.Fatalf("unexpected command: %#v", command)
	}

	command, err = parseCommand("native", []string{"task", "add", "T-001", "--title", "Define task doc format", "--plan", "native-backend-v2"})
	if err != nil {
		t.Fatalf("parse native task add: %v", err)
	}
	if command.Name != "native task add" || command.Ref != "T-001" || command.PlanRef != "native-backend-v2" {
		t.Fatalf("unexpected command: %#v", command)
	}

	command, err = parseCommand("native", []string{"git", "capture", "T-001", "--branch", "feature/native", "--base", "main"})
	if err != nil {
		t.Fatalf("parse native git capture: %v", err)
	}
	if command.Name != "native git capture" || command.Ref != "T-001" || command.Branch != "feature/native" || command.BaseBranch != "main" {
		t.Fatalf("unexpected command: %#v", command)
	}

	command, err = parseCommand("native", []string{"import", "taskwarrior"})
	if err != nil {
		t.Fatalf("parse native import taskwarrior: %v", err)
	}
	if command.Name != "native import taskwarrior" {
		t.Fatalf("unexpected command: %#v", command)
	}
}

func TestRunnerListUsesTaskwarriorStore(t *testing.T) {
	var stdout, stderr bytes.Buffer
	runner := Runner{Stdout: &stdout, Stderr: &stderr}
	configPath := writeConfig(t, writeFakeTaskCommand(t))

	code := runner.Run([]string{"--config", configPath, "list"})

	if code != 0 {
		t.Fatalf("expected success, got %d stderr=%q", code, stderr.String())
	}
	output := stdout.String()
	for _, fragment := range []string{"ref", "exec_state", "status", "Test draft task", "1"} {
		if !strings.Contains(output, fragment) {
			t.Fatalf("expected %q in output %q", fragment, output)
		}
	}
	if strings.Contains(output, "gh#1") {
		t.Fatalf("expected local draft ref to stay unchanged, got %q", output)
	}
	if strings.Contains(output, "provider") || strings.Contains(output, "doc_path") {
		t.Fatalf("expected compact list columns, got %q", output)
	}
}

func TestRunnerListCompactsGitHubTrackedRefs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	runner := Runner{Stdout: &stdout, Stderr: &stderr}
	configPath := writeConfig(t, writeTrackedTaskCommand(t))

	code := runner.Run([]string{"--config", configPath, "list"})

	if code != 0 {
		t.Fatalf("expected success, got %d stderr=%q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "gh#42") {
		t.Fatalf("expected compact github ref in output %q", output)
	}
	if strings.Contains(output, "github:skel84/gpu_control_plane#42") {
		t.Fatalf("expected raw github ref to be hidden in list output %q", output)
	}
}

func TestRunnerListWideShowsFullColumns(t *testing.T) {
	var stdout, stderr bytes.Buffer
	runner := Runner{Stdout: &stdout, Stderr: &stderr}
	configPath := writeConfig(t, writeTrackedTaskCommand(t))

	code := runner.Run([]string{"--config", configPath, "list", "--wide"})

	if code != 0 {
		t.Fatalf("expected success, got %d stderr=%q", code, stderr.String())
	}
	output := stdout.String()
	for _, fragment := range []string{"provider", "doc_path", "project", "gh#42"} {
		if !strings.Contains(output, fragment) {
			t.Fatalf("expected %q in output %q", fragment, output)
		}
	}
}

func TestRunnerInitCreatesScaffoldWithoutConfig(t *testing.T) {
	var stdout, stderr bytes.Buffer
	runner := Runner{Stdout: &stdout, Stderr: &stderr}

	root := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		if chdirErr := os.Chdir(cwd); chdirErr != nil {
			t.Fatalf("restore cwd: %v", chdirErr)
		}
	}()
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	code := runner.Run([]string{"init", "--repo", "skel84/example", "--task-command", "/usr/bin/task"})

	if code != 0 {
		t.Fatalf("expected success, got %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Initialized repo-local AgentQ scaffold.") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
	for _, path := range []string{
		"agentq.toml",
		".agentq-task/taskrc",
		".agentq-task/hooks/on-add.agentq.py",
		".codex/agentq.md",
		"AGENTS.md",
	} {
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
			t.Fatalf("expected %s: %v", path, err)
		}
	}
	hookInfo, err := os.Stat(filepath.Join(root, ".agentq-task", "hooks", "on-add.agentq.py"))
	if err != nil {
		t.Fatalf("stat hook: %v", err)
	}
	if hookInfo.Mode().Perm() != 0o755 {
		t.Fatalf("expected executable hook, got %#o", hookInfo.Mode().Perm())
	}
}

func TestRunnerReportsUnimplementedRemoteCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	runner := Runner{Stdout: &stdout, Stderr: &stderr}
	configPath := writeLinearConfig(t, writeFakeTaskCommand(t))

	code := runner.Run([]string{"--config", configPath, "sync", "pull"})

	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "remote provider support that is not implemented yet") {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

func TestRunnerNativeInitCreatesStore(t *testing.T) {
	var stdout, stderr bytes.Buffer
	runner := Runner{Stdout: &stdout, Stderr: &stderr}
	configPath := writeConfig(t, writeFakeTaskCommand(t))

	code := runner.Run([]string{"--config", configPath, "native", "init"})

	if code != 0 {
		t.Fatalf("expected success, got %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Initialized native store at") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(configPath), ".agentq", "state.db")); err != nil {
		t.Fatalf("expected native db: %v", err)
	}
}

func TestRunnerNativePlanTaskAndDocFlow(t *testing.T) {
	var stdout, stderr bytes.Buffer
	runner := Runner{Stdout: &stdout, Stderr: &stderr}
	configPath := writeConfig(t, writeFakeTaskCommand(t))

	for _, args := range [][]string{
		{"--config", configPath, "native", "init"},
		{"--config", configPath, "native", "plan", "add", "native-backend-v2", "--title", "Native Backend V2"},
		{"--config", configPath, "native", "task", "add", "T-001", "--title", "Define task doc format", "--plan", "native-backend-v2"},
		{"--config", configPath, "native", "doc", "init", "plan", "native-backend-v2"},
		{"--config", configPath, "native", "doc", "init", "task", "T-001"},
	} {
		stdout.Reset()
		stderr.Reset()
		code := runner.Run(args)
		if code != 0 {
			t.Fatalf("expected success for %v, got %d stderr=%q", args, code, stderr.String())
		}
	}

	root := filepath.Dir(configPath)
	for _, path := range []string{
		filepath.Join(root, ".agentq", "state.db"),
		filepath.Join(root, "docs", "plans", "native-backend-v2.md"),
		filepath.Join(root, "docs", "tasks", "T-001-define-task-doc-format.md"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected path %q: %v", path, err)
		}
	}
}
