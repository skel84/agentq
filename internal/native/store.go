package native

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schemaVersion = "1"

type InitResult struct {
	RepoRoot string
	StateDir string
	DBPath   string
	TasksDir string
	PlansDir string
}

func Init(repoRoot string) (InitResult, error) {
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		return InitResult{}, err
	}

	result := InitResult{
		RepoRoot: root,
		StateDir: filepath.Join(root, ".agentq"),
		DBPath:   filepath.Join(root, ".agentq", "state.db"),
		TasksDir: filepath.Join(root, "docs", "tasks"),
		PlansDir: filepath.Join(root, "docs", "plans"),
	}

	for _, path := range []string{
		result.StateDir,
		filepath.Join(result.StateDir, "cache"),
		filepath.Join(result.StateDir, "exports"),
		result.TasksDir,
		result.PlansDir,
	} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			return InitResult{}, err
		}
	}

	db, err := sql.Open("sqlite", result.DBPath)
	if err != nil {
		return InitResult{}, err
	}
	defer db.Close()

	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return InitResult{}, err
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		return InitResult{}, err
	}
	if _, err := db.Exec(
		`INSERT INTO metadata(key, value) VALUES('schema_version', ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		schemaVersion,
	); err != nil {
		return InitResult{}, err
	}

	return result, nil
}

func SchemaVersion(dbPath string) (string, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return "", err
	}
	defer db.Close()

	var version string
	if err := db.QueryRow(`SELECT value FROM metadata WHERE key = 'schema_version'`).Scan(&version); err != nil {
		return "", fmt.Errorf("read schema version: %w", err)
	}
	return version, nil
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS metadata (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS plans (
  id INTEGER PRIMARY KEY,
  ref TEXT NOT NULL UNIQUE,
  slug TEXT NOT NULL,
  title TEXT NOT NULL,
  status TEXT NOT NULL,
  summary TEXT NOT NULL DEFAULT '',
  doc_path TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tasks (
  id INTEGER PRIMARY KEY,
  ref TEXT NOT NULL UNIQUE,
  slug TEXT NOT NULL,
  title TEXT NOT NULL,
  status TEXT NOT NULL,
  exec_state TEXT NOT NULL,
  source_mode TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT '',
  remote_uid TEXT NOT NULL DEFAULT '',
  remote_key TEXT NOT NULL DEFAULT '',
  remote_url TEXT NOT NULL DEFAULT '',
  plan_id INTEGER REFERENCES plans(id) ON DELETE SET NULL,
  doc_path TEXT NOT NULL,
  branch TEXT NOT NULL DEFAULT '',
  pr_url TEXT NOT NULL DEFAULT '',
  assignee TEXT NOT NULL DEFAULT '',
  priority INTEGER,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS task_dependencies (
  task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  depends_on_task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  PRIMARY KEY(task_id, depends_on_task_id),
  CHECK(task_id <> depends_on_task_id)
);

CREATE TABLE IF NOT EXISTS task_git_state (
  task_id INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
  branch TEXT NOT NULL DEFAULT '',
  base_branch TEXT NOT NULL DEFAULT '',
  head_commit TEXT NOT NULL DEFAULT '',
  commit_count INTEGER NOT NULL DEFAULT 0,
  commit_range TEXT NOT NULL DEFAULT '',
  commit_shas_json TEXT NOT NULL DEFAULT '[]',
  changed_files_json TEXT NOT NULL DEFAULT '[]',
  working_tree_dirty INTEGER NOT NULL DEFAULT 0,
  captured_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sync_state (
  task_id INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
  fingerprint TEXT NOT NULL DEFAULT '',
  remote_status TEXT NOT NULL DEFAULT '',
  last_pushed_at TEXT NOT NULL DEFAULT '',
  last_error TEXT NOT NULL DEFAULT '',
  push_flags TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS generated_artifacts (
  path TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  source_ref TEXT NOT NULL DEFAULT '',
  generated_at TEXT NOT NULL,
  fingerprint TEXT NOT NULL DEFAULT ''
);
`
