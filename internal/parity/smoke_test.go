package parity

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type exportedTask struct {
	UUID        string `json:"uuid"`
	Description string `json:"description"`
}

func TestPythonGoParitySmoke(t *testing.T) {
	taskBinary := "/opt/homebrew/opt/task/bin/task"
	if _, err := os.Stat(taskBinary); err != nil {
		t.Skipf("taskwarrior binary not available at %s", taskBinary)
	}

	repoRoot := repoRoot(t)
	scratch := t.TempDir()
	dataDir := filepath.Join(scratch, "task-data")
	hooksDir := filepath.Join(scratch, "task-hooks")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("mkdir data dir: %v", err)
	}
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatalf("mkdir hooks dir: %v", err)
	}

	pythonRoot := filepath.Join(scratch, "python-repo")
	goRoot := filepath.Join(scratch, "go-repo")
	for _, root := range []string{pythonRoot, goRoot} {
		for _, path := range []string{
			filepath.Join(root, "docs", "plans"),
			filepath.Join(root, "docs", "tasks"),
		} {
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", path, err)
			}
		}
	}

	taskrcPath := filepath.Join(repoRoot, "taskwarrior", "agentq.taskrc.sample")
	pythonConfig := writeConfig(t, pythonRoot, taskBinary, taskrcPath, dataDir, hooksDir)
	goConfig := writeConfig(t, goRoot, taskBinary, taskrcPath, dataDir, hooksDir)

	rootTaskUUID := addTask(t, taskBinary, taskrcPath, dataDir, hooksDir, []string{
		"add",
		"+agentq",
		"project:agentq",
		"agentq_mode:draft",
		"agentq_provider:github",
		"agentq_exec_state:queued",
		"agentq_local_ref:1",
		"agentq_doc_status:draft",
		"agentq_doc_type:design",
		"agentq_doc_path:docs/plans/1-parity-root-task.md",
		"--",
		"Parity root task",
	}, "Parity root task")
	addTask(t, taskBinary, taskrcPath, dataDir, hooksDir, []string{
		"add",
		"+agentq",
		"project:agentq",
		"agentq_mode:draft",
		"agentq_provider:github",
		"agentq_exec_state:queued",
		"agentq_local_ref:2",
		"agentq_doc_status:draft",
		"agentq_doc_type:design",
		"agentq_doc_path:docs/plans/2-parity-dependent-task.md",
		"depends:" + rootTaskUUID,
		"--",
		"Parity dependent task",
	}, "Parity dependent task")

	pythonList := runPythonCLI(t, repoRoot, pythonRoot, pythonConfig, "list")
	goList := runGoCLI(t, repoRoot, goConfig, "list")
	if normalizeText(pythonList) != normalizeText(goList) {
		t.Fatalf("list output mismatch\npython:\n%s\ngo:\n%s", pythonList, goList)
	}

	runPythonCLI(t, repoRoot, pythonRoot, pythonConfig, "graph", "tasks")
	runGoCLI(t, repoRoot, goConfig, "graph", "tasks")
	assertFileEqual(
		t,
		filepath.Join(pythonRoot, "docs", "plans", "task-dependency-graph.md"),
		filepath.Join(goRoot, "docs", "plans", "task-dependency-graph.md"),
	)

	runPythonCLI(t, repoRoot, pythonRoot, pythonConfig, "doc", "init", "1")
	runGoCLI(t, repoRoot, goConfig, "doc", "init", "1")
	assertFileEqual(
		t,
		filepath.Join(pythonRoot, "docs", "plans", "1-parity-root-task.md"),
		filepath.Join(goRoot, "docs", "plans", "1-parity-root-task.md"),
	)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func writeConfig(
	t *testing.T,
	configDir, taskBinary, taskrcPath, dataDir, hooksDir string,
) string {
	t.Helper()
	configPath := filepath.Join(configDir, "agentq.toml")
	body := strings.Join([]string{
		"[planner]",
		`provider = "github"`,
		"",
		"[github]",
		`repo = "skel84/agentq"`,
		"",
		"[taskwarrior]",
		`command = ["` + taskBinary + `"]`,
		"extra_args = [",
		`  "rc:` + taskrcPath + `",`,
		`  "rc.data.location=` + dataDir + `",`,
		`  "rc.hooks.location=` + hooksDir + `",`,
		`  "rc.confirmation=off",`,
		`  "rc.verbose=nothing",`,
		"]",
		"",
	}, "\n")
	if err := os.WriteFile(configPath, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return configPath
}

func addTask(
	t *testing.T,
	taskBinary, taskrcPath, dataDir, hooksDir string,
	args []string,
	description string,
) string {
	t.Helper()
	baseArgs := []string{
		"rc:" + taskrcPath,
		"rc.data.location=" + dataDir,
		"rc.hooks.location=" + hooksDir,
		"rc.confirmation=off",
		"rc.verbose=nothing",
	}
	addCommand := exec.Command(taskBinary, append(baseArgs, args...)...)
	output, err := addCommand.CombinedOutput()
	if err != nil {
		t.Fatalf("task add failed: %v\n%s", err, string(output))
	}

	exportCommand := exec.Command(taskBinary, append(baseArgs, "status.any:", "+agentq", "export")...)
	output, err = exportCommand.CombinedOutput()
	if err != nil {
		t.Fatalf("task export failed: %v\n%s", err, string(output))
	}
	var tasks []exportedTask
	if err := json.Unmarshal(output, &tasks); err != nil {
		t.Fatalf("unmarshal task export: %v\n%s", err, string(output))
	}
	for _, task := range tasks {
		if task.Description == description {
			return task.UUID
		}
	}
	t.Fatalf("task %q not found in export", description)
	return ""
}

func runPythonCLI(
	t *testing.T,
	repoRoot, workdir, configPath string,
	args ...string,
) string {
	t.Helper()
	command := exec.Command("python3", append([]string{"-m", "agentq", "--config", configPath}, args...)...)
	command.Dir = workdir
	command.Env = append(os.Environ(), "PYTHONPATH="+filepath.Join(repoRoot, "src"))
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("python command failed: %v\n%s", err, string(output))
	}
	return string(output)
}

func runGoCLI(t *testing.T, repoRoot, configPath string, args ...string) string {
	t.Helper()
	command := exec.Command("go", append([]string{"run", "./cmd/agentq", "--config", configPath}, args...)...)
	command.Dir = repoRoot
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go command failed: %v\n%s", err, string(output))
	}
	return string(output)
}

func normalizeText(value string) string {
	lines := strings.Split(strings.TrimSpace(value), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

func assertFileEqual(t *testing.T, leftPath, rightPath string) {
	t.Helper()
	left, err := os.ReadFile(leftPath)
	if err != nil {
		t.Fatalf("read %s: %v", leftPath, err)
	}
	right, err := os.ReadFile(rightPath)
	if err != nil {
		t.Fatalf("read %s: %v", rightPath, err)
	}
	if normalizeText(string(left)) != normalizeText(string(right)) {
		t.Fatalf(
			"file mismatch between %s and %s\nleft:\n%s\nright:\n%s",
			leftPath,
			rightPath,
			string(left),
			string(right),
		)
	}
}
