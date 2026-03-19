package native

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const schemaVersion = "2"

var ErrNotFound = errors.New("native record not found")

type InitResult struct {
	RepoRoot string
	StateDir string
	DBPath   string
	TasksDir string
	PlansDir string
}

type Store struct {
	Layout InitResult
}

type Plan struct {
	ID        int64
	Ref       string
	Slug      string
	Title     string
	Status    string
	Summary   string
	DocPath   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Task struct {
	ID              int64
	Ref             string
	Slug            string
	Title           string
	Status          string
	ExecState       string
	SourceMode      string
	Provider        string
	RemoteUID       string
	RemoteKey       string
	RemoteURL       string
	PlanRef         string
	PlanDocPath     string
	PlanningDocPath string
	DocPath         string
	Branch          string
	PRURL           string
	Assignee        string
	Priority        sql.NullInt64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TaskInput struct {
	Ref             string
	Title           string
	Status          string
	ExecState       string
	SourceMode      string
	Provider        string
	RemoteUID       string
	RemoteKey       string
	RemoteURL       string
	PlanRef         string
	PlanningDocPath string
	DocPath         string
	Branch          string
	PRURL           string
	Assignee        string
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
	if err := applyMigrations(db); err != nil {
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

func Open(repoRoot string) (Store, error) {
	layout, err := Init(repoRoot)
	if err != nil {
		return Store{}, err
	}
	return Store{Layout: layout}, nil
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

func (s Store) openDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", s.Layout.DBPath)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (s Store) AddPlan(ref, title, status string) (Plan, error) {
	if strings.TrimSpace(ref) == "" {
		return Plan{}, fmt.Errorf("plan ref must not be empty")
	}
	if strings.TrimSpace(title) == "" {
		return Plan{}, fmt.Errorf("plan title must not be empty")
	}
	if strings.TrimSpace(status) == "" {
		status = "draft"
	}
	slug := slugify(title)
	now := time.Now().UTC()
	docPath := filepath.ToSlash(filepath.Join("docs", "plans", slug+".md"))

	db, err := s.openDB()
	if err != nil {
		return Plan{}, err
	}
	defer db.Close()

	_, err = db.Exec(
		`INSERT INTO plans(ref, slug, title, status, summary, doc_path, created_at, updated_at)
		 VALUES(?, ?, ?, ?, '', ?, ?, ?)`,
		ref,
		slug,
		title,
		status,
		docPath,
		now.Format(time.RFC3339),
		now.Format(time.RFC3339),
	)
	if err != nil {
		return Plan{}, err
	}
	return s.GetPlan(ref)
}

func (s Store) GetPlan(ref string) (Plan, error) {
	db, err := s.openDB()
	if err != nil {
		return Plan{}, err
	}
	defer db.Close()

	var plan Plan
	var createdAt string
	var updatedAt string
	err = db.QueryRow(
		`SELECT id, ref, slug, title, status, summary, doc_path, created_at, updated_at
		   FROM plans
		  WHERE ref = ?`,
		ref,
	).Scan(
		&plan.ID,
		&plan.Ref,
		&plan.Slug,
		&plan.Title,
		&plan.Status,
		&plan.Summary,
		&plan.DocPath,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Plan{}, ErrNotFound
		}
		return Plan{}, err
	}
	plan.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return Plan{}, err
	}
	plan.UpdatedAt, err = time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		return Plan{}, err
	}
	return plan, nil
}

func (s Store) AddTask(input TaskInput) (Task, error) {
	if strings.TrimSpace(input.Ref) == "" {
		return Task{}, fmt.Errorf("task ref must not be empty")
	}
	if strings.TrimSpace(input.Title) == "" {
		return Task{}, fmt.Errorf("task title must not be empty")
	}
	if strings.TrimSpace(input.Status) == "" {
		input.Status = "pending"
	}
	if strings.TrimSpace(input.ExecState) == "" {
		input.ExecState = "queued"
	}
	if strings.TrimSpace(input.SourceMode) == "" {
		input.SourceMode = "local"
	}

	var planID any = nil
	var planDocPath string
	if strings.TrimSpace(input.PlanRef) != "" {
		plan, err := s.GetPlan(input.PlanRef)
		if err != nil {
			return Task{}, err
		}
		planID = plan.ID
		planDocPath = plan.DocPath
	}
	if strings.TrimSpace(input.PlanningDocPath) == "" {
		input.PlanningDocPath = planDocPath
	}

	slug := slugify(input.Title)
	now := time.Now().UTC()
	docPath := input.DocPath
	if strings.TrimSpace(docPath) == "" {
		docPath = filepath.ToSlash(filepath.Join("docs", "tasks", docRefSegment(input.Ref)+"-"+slug+".md"))
	}

	db, err := s.openDB()
	if err != nil {
		return Task{}, err
	}
	defer db.Close()

	_, err = db.Exec(
		`INSERT INTO tasks(
			ref, slug, title, status, exec_state, source_mode, provider, remote_uid, remote_key, remote_url,
			plan_id, planning_doc_path, doc_path, branch, pr_url, assignee, priority, created_at, updated_at
		  ) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)`,
		input.Ref,
		slug,
		input.Title,
		input.Status,
		input.ExecState,
		input.SourceMode,
		input.Provider,
		input.RemoteUID,
		input.RemoteKey,
		input.RemoteURL,
		planID,
		input.PlanningDocPath,
		docPath,
		input.Branch,
		input.PRURL,
		input.Assignee,
		now.Format(time.RFC3339),
		now.Format(time.RFC3339),
	)
	if err != nil {
		return Task{}, err
	}
	return s.GetTask(input.Ref)
}

func (s Store) UpsertTask(input TaskInput) (Task, error) {
	if strings.TrimSpace(input.Ref) == "" {
		return Task{}, fmt.Errorf("task ref must not be empty")
	}
	if strings.TrimSpace(input.Title) == "" {
		return Task{}, fmt.Errorf("task title must not be empty")
	}
	if strings.TrimSpace(input.Status) == "" {
		input.Status = "pending"
	}
	if strings.TrimSpace(input.ExecState) == "" {
		input.ExecState = "queued"
	}
	if strings.TrimSpace(input.SourceMode) == "" {
		input.SourceMode = "local"
	}

	var planID any = nil
	var planDocPath string
	if strings.TrimSpace(input.PlanRef) != "" {
		plan, err := s.GetPlan(input.PlanRef)
		if err != nil {
			return Task{}, err
		}
		planID = plan.ID
		planDocPath = plan.DocPath
	}
	if strings.TrimSpace(input.PlanningDocPath) == "" {
		input.PlanningDocPath = planDocPath
	}

	slug := slugify(input.Title)
	now := time.Now().UTC()
	docPath := input.DocPath
	if strings.TrimSpace(docPath) == "" {
		docPath = filepath.ToSlash(filepath.Join("docs", "tasks", docRefSegment(input.Ref)+"-"+slug+".md"))
	}

	db, err := s.openDB()
	if err != nil {
		return Task{}, err
	}
	defer db.Close()

	_, err = db.Exec(
		`INSERT INTO tasks(
			ref, slug, title, status, exec_state, source_mode, provider, remote_uid, remote_key, remote_url,
			plan_id, planning_doc_path, doc_path, branch, pr_url, assignee, priority, created_at, updated_at
		  ) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)
		  ON CONFLICT(ref) DO UPDATE SET
		    slug = excluded.slug,
		    title = excluded.title,
		    status = excluded.status,
		    exec_state = excluded.exec_state,
		    source_mode = excluded.source_mode,
		    provider = excluded.provider,
		    remote_uid = excluded.remote_uid,
		    remote_key = excluded.remote_key,
		    remote_url = excluded.remote_url,
		    plan_id = excluded.plan_id,
		    planning_doc_path = excluded.planning_doc_path,
		    doc_path = excluded.doc_path,
		    branch = excluded.branch,
		    pr_url = excluded.pr_url,
		    assignee = excluded.assignee,
		    updated_at = excluded.updated_at`,
		input.Ref,
		slug,
		input.Title,
		input.Status,
		input.ExecState,
		input.SourceMode,
		input.Provider,
		input.RemoteUID,
		input.RemoteKey,
		input.RemoteURL,
		planID,
		input.PlanningDocPath,
		docPath,
		input.Branch,
		input.PRURL,
		input.Assignee,
		now.Format(time.RFC3339),
		now.Format(time.RFC3339),
	)
	if err != nil {
		return Task{}, err
	}
	return s.GetTask(input.Ref)
}

func (s Store) GetTask(ref string) (Task, error) {
	db, err := s.openDB()
	if err != nil {
		return Task{}, err
	}
	defer db.Close()

	var task Task
	var createdAt string
	var updatedAt string
	err = db.QueryRow(
		`SELECT
		    tasks.id,
		    tasks.ref,
		    tasks.slug,
		    tasks.title,
		    tasks.status,
		    tasks.exec_state,
		    tasks.source_mode,
		    tasks.provider,
		    tasks.remote_uid,
		    tasks.remote_key,
		    tasks.remote_url,
		    COALESCE(plans.ref, ''),
		    COALESCE(plans.doc_path, ''),
		    tasks.planning_doc_path,
		    tasks.doc_path,
		    tasks.branch,
		    tasks.pr_url,
		    tasks.assignee,
		    tasks.priority,
		    tasks.created_at,
		    tasks.updated_at
		  FROM tasks
		  LEFT JOIN plans ON plans.id = tasks.plan_id
		  WHERE tasks.ref = ?`,
		ref,
	).Scan(
		&task.ID,
		&task.Ref,
		&task.Slug,
		&task.Title,
		&task.Status,
		&task.ExecState,
		&task.SourceMode,
		&task.Provider,
		&task.RemoteUID,
		&task.RemoteKey,
		&task.RemoteURL,
		&task.PlanRef,
		&task.PlanDocPath,
		&task.PlanningDocPath,
		&task.DocPath,
		&task.Branch,
		&task.PRURL,
		&task.Assignee,
		&task.Priority,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, ErrNotFound
		}
		return Task{}, err
	}
	task.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return Task{}, err
	}
	task.UpdatedAt, err = time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		return Task{}, err
	}
	return task, nil
}

func (s Store) SetTaskDependencies(ref string, dependencyRefs []string) error {
	task, err := s.GetTask(ref)
	if err != nil {
		return err
	}

	db, err := s.openDB()
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM task_dependencies WHERE task_id = ?`, task.ID); err != nil {
		return err
	}
	for _, depRef := range dependencyRefs {
		depRef = strings.TrimSpace(depRef)
		if depRef == "" || depRef == ref {
			continue
		}
		dependency, err := s.GetTask(depRef)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO task_dependencies(task_id, depends_on_task_id) VALUES(?, ?)`,
			task.ID,
			dependency.ID,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s Store) TaskDependencies(ref string) ([]string, error) {
	task, err := s.GetTask(ref)
	if err != nil {
		return nil, err
	}

	db, err := s.openDB()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(
		`SELECT depends.ref
		   FROM task_dependencies
		   JOIN tasks depends ON depends.id = task_dependencies.depends_on_task_id
		  WHERE task_dependencies.task_id = ?
		  ORDER BY depends.ref`,
		task.ID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refs []string
	for rows.Next() {
		var depRef string
		if err := rows.Scan(&depRef); err != nil {
			return nil, err
		}
		refs = append(refs, depRef)
	}
	return refs, rows.Err()
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastWasDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastWasDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastWasDash = false
		default:
			if !lastWasDash && builder.Len() > 0 {
				builder.WriteRune('-')
				lastWasDash = true
			}
		}
	}
	slug := strings.Trim(builder.String(), "-")
	if slug == "" {
		return "item"
	}
	return slug
}

func docRefSegment(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "task"
	}
	var builder strings.Builder
	lastWasDash := false
	for _, r := range ref {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastWasDash = false
		case r >= 'A' && r <= 'Z':
			builder.WriteRune(r)
			lastWasDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastWasDash = false
		case r == '-' || r == '_' || r == '.':
			builder.WriteRune(r)
			lastWasDash = false
		default:
			if !lastWasDash && builder.Len() > 0 {
				builder.WriteRune('-')
				lastWasDash = true
			}
		}
	}
	result := strings.Trim(builder.String(), "-")
	if result == "" {
		return "task"
	}
	return result
}

func applyMigrations(db *sql.DB) error {
	statements := []string{
		`ALTER TABLE tasks ADD COLUMN planning_doc_path TEXT NOT NULL DEFAULT ''`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil && !strings.Contains(err.Error(), "duplicate column name") {
			return err
		}
	}
	if _, err := db.Exec(
		`UPDATE tasks
		    SET planning_doc_path = COALESCE(
		      NULLIF(planning_doc_path, ''),
		      (SELECT COALESCE(doc_path, '') FROM plans WHERE plans.id = tasks.plan_id),
		      ''
		    )`,
	); err != nil {
		return err
	}
	return nil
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
  planning_doc_path TEXT NOT NULL DEFAULT '',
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
