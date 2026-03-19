package native

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type GitSnapshot struct {
	TaskRef          string
	Branch           string
	BaseBranch       string
	HeadCommit       string
	CommitCount      int
	CommitRange      string
	CommitSHAs       []string
	ChangedFiles     []string
	WorkingTreeDirty bool
	CapturedAt       time.Time
}

type GitCaptureOptions struct {
	Branch string
	Base   string
}

func CaptureGitState(repoRoot string, options GitCaptureOptions) (GitSnapshot, error) {
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		return GitSnapshot{}, err
	}

	branch := strings.TrimSpace(options.Branch)
	if branch == "" {
		branch, err = gitOutput(root, "branch", "--show-current")
		if err != nil {
			return GitSnapshot{}, err
		}
	}
	if branch == "" {
		return GitSnapshot{}, fmt.Errorf("could not determine git branch")
	}

	base := strings.TrimSpace(options.Base)
	if base == "" {
		base = "main"
	}

	headCommit, err := gitOutput(root, "rev-parse", branch)
	if err != nil {
		return GitSnapshot{}, err
	}

	commitRange := fmt.Sprintf("%s..%s", base, branch)
	commitLines, err := gitLines(root, "rev-list", "--reverse", commitRange)
	if err != nil {
		return GitSnapshot{}, err
	}

	diffFiles, err := gitLines(root, "diff", "--name-only", base+"..."+branch)
	if err != nil {
		return GitSnapshot{}, err
	}

	statusLines, err := gitLines(root, "status", "--porcelain")
	if err != nil {
		return GitSnapshot{}, err
	}
	workingTreeDirty := len(statusLines) > 0

	changedFiles := make([]string, 0, len(diffFiles)+len(statusLines))
	changedFiles = append(changedFiles, diffFiles...)
	for _, line := range statusLines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if len(line) >= 4 {
			changedFiles = append(changedFiles, strings.TrimSpace(line[3:]))
		}
	}
	changedFiles = uniqueSorted(changedFiles)

	return GitSnapshot{
		Branch:           branch,
		BaseBranch:       base,
		HeadCommit:       headCommit,
		CommitCount:      len(commitLines),
		CommitRange:      commitRange,
		CommitSHAs:       commitLines,
		ChangedFiles:     changedFiles,
		WorkingTreeDirty: workingTreeDirty,
		CapturedAt:       time.Now().UTC(),
	}, nil
}

func (s Store) SaveGitSnapshot(taskRef string, snapshot GitSnapshot) (GitSnapshot, error) {
	task, err := s.GetTask(taskRef)
	if err != nil {
		return GitSnapshot{}, err
	}

	db, err := s.openDB()
	if err != nil {
		return GitSnapshot{}, err
	}
	defer db.Close()

	commitSHAsJSON, err := json.Marshal(snapshot.CommitSHAs)
	if err != nil {
		return GitSnapshot{}, err
	}
	changedFilesJSON, err := json.Marshal(snapshot.ChangedFiles)
	if err != nil {
		return GitSnapshot{}, err
	}

	if _, err := db.Exec(`UPDATE tasks SET branch = ?, updated_at = ? WHERE id = ?`,
		snapshot.Branch,
		snapshot.CapturedAt.Format(time.RFC3339),
		task.ID,
	); err != nil {
		return GitSnapshot{}, err
	}

	_, err = db.Exec(
		`INSERT INTO task_git_state(
			task_id, branch, base_branch, head_commit, commit_count, commit_range,
			commit_shas_json, changed_files_json, working_tree_dirty, captured_at
		  ) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		  ON CONFLICT(task_id) DO UPDATE SET
		    branch = excluded.branch,
		    base_branch = excluded.base_branch,
		    head_commit = excluded.head_commit,
		    commit_count = excluded.commit_count,
		    commit_range = excluded.commit_range,
		    commit_shas_json = excluded.commit_shas_json,
		    changed_files_json = excluded.changed_files_json,
		    working_tree_dirty = excluded.working_tree_dirty,
		    captured_at = excluded.captured_at`,
		task.ID,
		snapshot.Branch,
		snapshot.BaseBranch,
		snapshot.HeadCommit,
		snapshot.CommitCount,
		snapshot.CommitRange,
		string(commitSHAsJSON),
		string(changedFilesJSON),
		boolToInt(snapshot.WorkingTreeDirty),
		snapshot.CapturedAt.Format(time.RFC3339),
	)
	if err != nil {
		return GitSnapshot{}, err
	}

	snapshot.TaskRef = task.Ref
	return snapshot, nil
}

func (s Store) GetGitSnapshot(taskRef string) (GitSnapshot, error) {
	task, err := s.GetTask(taskRef)
	if err != nil {
		return GitSnapshot{}, err
	}

	db, err := s.openDB()
	if err != nil {
		return GitSnapshot{}, err
	}
	defer db.Close()

	var snapshot GitSnapshot
	var commitSHAsJSON string
	var changedFilesJSON string
	var workingTreeDirty int
	var capturedAt string
	err = db.QueryRow(
		`SELECT branch, base_branch, head_commit, commit_count, commit_range,
		        commit_shas_json, changed_files_json, working_tree_dirty, captured_at
		   FROM task_git_state
		  WHERE task_id = ?`,
		task.ID,
	).Scan(
		&snapshot.Branch,
		&snapshot.BaseBranch,
		&snapshot.HeadCommit,
		&snapshot.CommitCount,
		&snapshot.CommitRange,
		&commitSHAsJSON,
		&changedFilesJSON,
		&workingTreeDirty,
		&capturedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GitSnapshot{}, ErrNotFound
		}
		return GitSnapshot{}, err
	}
	if err := json.Unmarshal([]byte(commitSHAsJSON), &snapshot.CommitSHAs); err != nil {
		return GitSnapshot{}, err
	}
	if err := json.Unmarshal([]byte(changedFilesJSON), &snapshot.ChangedFiles); err != nil {
		return GitSnapshot{}, err
	}
	snapshot.WorkingTreeDirty = workingTreeDirty != 0
	snapshot.CapturedAt, err = time.Parse(time.RFC3339, capturedAt)
	if err != nil {
		return GitSnapshot{}, err
	}
	snapshot.TaskRef = task.Ref
	return snapshot, nil
}

func gitOutput(repoRoot string, args ...string) (string, error) {
	command := exec.Command("git", args...)
	command.Dir = repoRoot
	output, err := command.CombinedOutput()
	text := strings.TrimRight(string(output), "\r\n")
	if err != nil {
		if text == "" {
			return "", err
		}
		return "", errors.New(text)
	}
	return text, nil
}

func gitLines(repoRoot string, args ...string) ([]string, error) {
	output, err := gitOutput(repoRoot, args...)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(output) == "" {
		return nil, nil
	}
	lines := strings.Split(output, "\n")
	values := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			values = append(values, line)
		}
	}
	return values, nil
}

func uniqueSorted(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	slices.Sort(result)
	return result
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
