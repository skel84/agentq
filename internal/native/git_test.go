package native

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCaptureGitStateAndSyncTaskDoc(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write README: %v", err)
	}
	runGit(t, repoRoot, "add", "README.md")
	runGit(t, repoRoot, "commit", "-m", "initial commit")

	if err := os.WriteFile(filepath.Join(repoRoot, "README.md"), []byte("hello\nworld\n"), 0o644); err != nil {
		t.Fatalf("update README: %v", err)
	}

	store, err := Open(repoRoot)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := store.AddPlan("native-backend-v2", "Native Backend V2", "draft"); err != nil {
		t.Fatalf("AddPlan: %v", err)
	}
	task, err := store.AddTask(TaskInput{
		Ref:       "T-001",
		Title:     "Capture git state",
		PlanRef:   "native-backend-v2",
		Status:    "pending",
		ExecState: "active",
	})
	if err != nil {
		t.Fatalf("AddTask: %v", err)
	}
	if _, err := WriteTaskDoc(task, repoRoot, false); err != nil {
		t.Fatalf("WriteTaskDoc: %v", err)
	}

	snapshot, err := CaptureGitState(repoRoot, GitCaptureOptions{Base: "main"})
	if err != nil {
		t.Fatalf("CaptureGitState: %v", err)
	}
	if snapshot.Branch != "main" {
		t.Fatalf("expected branch main, got %q", snapshot.Branch)
	}
	if !snapshot.WorkingTreeDirty {
		t.Fatalf("expected dirty working tree")
	}
	if !contains(snapshot.ChangedFiles, "README.md") {
		t.Fatalf("expected changed files to include README.md: %#v", snapshot.ChangedFiles)
	}

	snapshot, err = store.SaveGitSnapshot(task.Ref, snapshot)
	if err != nil {
		t.Fatalf("SaveGitSnapshot: %v", err)
	}
	if _, err := store.GetGitSnapshot(task.Ref); err != nil {
		t.Fatalf("GetGitSnapshot: %v", err)
	}

	path, err := SyncTaskDoc(task, snapshot, repoRoot)
	if err != nil {
		t.Fatalf("SyncTaskDoc: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read task doc: %v", err)
	}
	text := string(body)
	for _, fragment := range []string{
		"- Branch: `main`",
		"- Working tree dirty: `true`",
		"`README.md`",
		"- Source mode: `local`",
	} {
		if !strings.Contains(text, fragment) {
			t.Fatalf("expected %q in %q", fragment, text)
		}
	}
}

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "init", "-b", "main")
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = dir
	command.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=AgentQ",
		"GIT_AUTHOR_EMAIL=agentq@example.com",
		"GIT_COMMITTER_NAME=AgentQ",
		"GIT_COMMITTER_EMAIL=agentq@example.com",
	)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(output))
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
