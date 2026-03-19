package bootstrap

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
)

const (
	defaultPlanner    = "github"
	defaultTaskRC     = ".agentq-task/taskrc"
	defaultHookPath   = ".agentq-task/hooks/on-add.agentq.py"
	defaultCodexPath  = ".codex/agentq.md"
	defaultAgentsPath = "AGENTS.md"
	defaultConfigPath = "agentq.toml"
)

//go:embed templates/*
var templateFS embed.FS

type Options struct {
	RepoRoot    string
	ConfigPath  string
	Planner     string
	Repo        string
	Team        string
	TaskCommand string
	Force       bool
}

type Result struct {
	Created []string
	Updated []string
	Skipped []string
}

type templateData struct {
	Planner             string
	Repo                string
	Team                string
	TaskCommand         string
	DefaultLocalProject string
	ConfigRelPath       string
}

func Init(options Options) (Result, error) {
	var result Result

	repoRoot, err := filepath.Abs(strings.TrimSpace(options.RepoRoot))
	if err != nil {
		return result, err
	}

	configPath := strings.TrimSpace(options.ConfigPath)
	if configPath == "" {
		configPath = defaultConfigPath
	}
	configAbs := configPath
	if !filepath.IsAbs(configAbs) {
		configAbs = filepath.Join(repoRoot, configPath)
	}
	configAbs = filepath.Clean(configAbs)
	configRel, err := filepath.Rel(repoRoot, configAbs)
	if err != nil {
		return result, err
	}
	if strings.HasPrefix(configRel, "..") {
		return result, fmt.Errorf("config path must be inside the repo root")
	}

	planner := strings.ToLower(strings.TrimSpace(options.Planner))
	if planner == "" {
		planner = defaultPlanner
	}
	if planner != "github" && planner != "linear" {
		return result, fmt.Errorf("unsupported planner %q", planner)
	}

	taskCommand := strings.TrimSpace(options.TaskCommand)
	if taskCommand == "" {
		taskCommand = detectTaskCommand()
	}

	repo := strings.TrimSpace(options.Repo)
	team := strings.TrimSpace(options.Team)
	if planner == "github" && repo == "" {
		repo = detectGitHubRepo(repoRoot)
		if repo == "" {
			repo = "owner/repo"
		}
	}
	if planner == "linear" && team == "" {
		team = "ENG"
	}

	defaultProject := defaultLocalProject(planner, repo, team, repoRoot)
	data := templateData{
		Planner:             planner,
		Repo:                repo,
		Team:                team,
		TaskCommand:         taskCommand,
		DefaultLocalProject: defaultProject,
		ConfigRelPath:       filepath.ToSlash(configRel),
	}

	files := []struct {
		path     string
		template string
		mode     os.FileMode
	}{
		{path: configAbs, template: configTemplate(planner), mode: 0o644},
		{path: filepath.Join(repoRoot, defaultTaskRC), template: "taskrc.tmpl", mode: 0o644},
		{path: filepath.Join(repoRoot, defaultHookPath), template: "on-add.agentq.py.tmpl", mode: 0o755},
		{path: filepath.Join(repoRoot, defaultCodexPath), template: "codex-agentq.md.tmpl", mode: 0o644},
		{path: filepath.Join(repoRoot, "docs/plans/.gitkeep"), template: "", mode: 0o644},
		{path: filepath.Join(repoRoot, "docs/tasks/.gitkeep"), template: "", mode: 0o644},
	}

	for _, file := range files {
		body := []byte{}
		if file.template != "" {
			rendered, renderErr := renderTemplate(file.template, data)
			if renderErr != nil {
				return result, renderErr
			}
			body = rendered
		}
		if err := writeManagedFile(repoRoot, file.path, body, file.mode, options.Force, &result); err != nil {
			return result, err
		}
	}

	if err := ensureGitIgnore(repoRoot, options.Force, &result); err != nil {
		return result, err
	}
	if err := ensureAgentsFile(repoRoot, options.Force, &result); err != nil {
		return result, err
	}
	return result, nil
}

func configTemplate(planner string) string {
	if planner == "linear" {
		return "config.linear.toml.tmpl"
	}
	return "config.github.toml.tmpl"
}

func renderTemplate(name string, data templateData) ([]byte, error) {
	body, err := templateFS.ReadFile(filepath.ToSlash(filepath.Join("templates", name)))
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New(name).Funcs(template.FuncMap{
		"tomlString": tomlString,
	}).Parse(string(body))
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, data); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func tomlString(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func detectTaskCommand() string {
	for _, candidate := range []string{
		"/opt/homebrew/opt/task/bin/task",
	} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	for _, name := range []string{"taskwarrior", "task"} {
		path, err := exec.LookPath(name)
		if err == nil {
			return path
		}
	}
	return "task"
}

func detectGitHubRepo(repoRoot string) string {
	output, err := exec.Command("git", "-C", repoRoot, "config", "--get", "remote.origin.url").Output()
	if err != nil {
		return ""
	}
	remote := strings.TrimSpace(string(output))
	if remote == "" {
		return ""
	}
	remote = strings.TrimSuffix(remote, ".git")
	for _, prefix := range []string{
		"https://github.com/",
		"ssh://git@github.com/",
		"git@github.com:",
	} {
		if strings.HasPrefix(remote, prefix) {
			return strings.TrimPrefix(remote, prefix)
		}
	}
	return ""
}

func defaultLocalProject(planner, repo, team, repoRoot string) string {
	switch planner {
	case "github":
		if repo != "" {
			parts := strings.Split(repo, "/")
			return parts[len(parts)-1]
		}
	case "linear":
		if team != "" {
			return team
		}
	}
	return filepath.Base(repoRoot)
}

func writeManagedFile(repoRoot, path string, body []byte, mode os.FileMode, force bool, result *Result) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if mode == 0 {
		mode = 0o644
	}

	rel, err := filepath.Rel(repoRoot, path)
	if err != nil {
		return err
	}
	rel = filepath.ToSlash(rel)

	info, statErr := os.Stat(path)
	existing, err := os.ReadFile(path)
	switch {
	case err == nil:
		if bytes.Equal(existing, body) {
			if info != nil && info.Mode().Perm() != mode {
				if err := os.Chmod(path, mode); err != nil {
					return err
				}
				result.Updated = append(result.Updated, rel)
				return nil
			}
			result.Skipped = append(result.Skipped, rel)
			return nil
		}
		if !force {
			result.Skipped = append(result.Skipped, rel)
			return nil
		}
		if err := os.WriteFile(path, body, mode); err != nil {
			return err
		}
		result.Updated = append(result.Updated, rel)
		return nil
	case os.IsNotExist(err):
		if err := os.WriteFile(path, body, mode); err != nil {
			return err
		}
		result.Created = append(result.Created, rel)
		return nil
	default:
		if statErr == nil {
			_ = info
		}
		return err
	}
}

func ensureGitIgnore(repoRoot string, _ bool, result *Result) error {
	path := filepath.Join(repoRoot, ".gitignore")
	entries := []string{
		".agentq/",
		".agentq-task/data/",
	}

	current := ""
	if body, err := os.ReadFile(path); err == nil {
		current = string(body)
	} else if !os.IsNotExist(err) {
		return err
	}

	missing := []string{}
	for _, entry := range entries {
		if !strings.Contains(current, entry) {
			missing = append(missing, entry)
		}
	}
	if len(missing) == 0 {
		result.Skipped = append(result.Skipped, ".gitignore")
		return nil
	}

	updated := current
	if updated != "" && !strings.HasSuffix(updated, "\n") {
		updated += "\n"
	}
	if updated != "" {
		updated += "\n"
	}
	updated += strings.Join(missing, "\n") + "\n"
	return writeManagedFile(repoRoot, path, []byte(updated), 0o644, true, result)
}

func ensureAgentsFile(repoRoot string, _ bool, result *Result) error {
	path := filepath.Join(repoRoot, defaultAgentsPath)
	block := strings.TrimSpace("## AgentQ\n\nRepository-local AgentQ instructions live in [`.codex/agentq.md`](.codex/agentq.md).\nUse `agentq --config ./agentq.toml ...` for AgentQ commands in this repo.\n") + "\n"

	current := ""
	if body, err := os.ReadFile(path); err == nil {
		current = string(body)
	} else if !os.IsNotExist(err) {
		return err
	}

	if strings.Contains(current, ".codex/agentq.md") {
		result.Skipped = append(result.Skipped, defaultAgentsPath)
		return nil
	}

	updated := block
	if strings.TrimSpace(current) != "" {
		updated = strings.TrimRight(current, "\n") + "\n\n" + block
	}
	return writeManagedFile(repoRoot, path, []byte(updated), 0o644, true, result)
}
