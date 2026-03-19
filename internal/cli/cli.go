package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/skel84/agentq/internal/bootstrap"
	"github.com/skel84/agentq/internal/config"
	"github.com/skel84/agentq/internal/documents"
	ghplanner "github.com/skel84/agentq/internal/github"
	"github.com/skel84/agentq/internal/native"
	"github.com/skel84/agentq/internal/planner"
	"github.com/skel84/agentq/internal/shadow"
	"github.com/skel84/agentq/internal/taskgraph"
	"github.com/skel84/agentq/internal/taskwarrior"
)

type Runner struct {
	Stdout io.Writer
	Stderr io.Writer
}

type Command struct {
	Name             string
	Usage            string
	HelpOnly         bool
	Ref              string
	Value            string
	Output           string
	IncludeCompleted bool
	Force            bool
	Target           string
	Title            string
	Status           string
	ExecState        string
	PlanRef          string
	Branch           string
	BaseBranch       string
	Planner          string
	Repo             string
	Team             string
	TaskCommand      string
	Wide             bool
}

type usageError struct {
	Usage string
}

type pullResult struct {
	created       int
	updated       int
	completed     int
	skippedClosed int
}

type pushResult struct {
	pushed int
	failed int
}

type remotePlanner interface {
	ListItems() ([]planner.RemoteItem, error)
	CreateFromDraft(task taskwarrior.Task) (planner.RemoteItem, error)
	TransitionActive(task taskwarrior.Task) error
	TransitionBlocked(task taskwarrior.Task) error
	EnsurePRComment(task taskwarrior.Task) (bool, error)
	EnsureClosed(task taskwarrior.Task) (bool, error)
}

func (e *usageError) Error() string {
	return "invalid command usage"
}

func (r Runner) Run(args []string) int {
	if r.Stdout == nil || r.Stderr == nil {
		panic("cli.Runner requires both Stdout and Stderr")
	}

	root := flag.NewFlagSet("agentq", flag.ContinueOnError)
	root.SetOutput(r.Stderr)
	configPath := root.String("config", "agentq.toml", "Path to agentq.toml configuration file")
	root.Usage = func() {
		fmt.Fprint(r.Stderr, rootUsage())
	}

	if err := root.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	rest := root.Args()
	if len(rest) == 0 {
		root.Usage()
		return 2
	}

	if rest[0] == "help" {
		root.Usage()
		return 0
	}

	command, err := parseCommand(rest[0], rest[1:])
	if err != nil {
		var usageErr *usageError
		if errors.As(err, &usageErr) {
			fmt.Fprint(r.Stderr, usageErr.Usage)
			return 2
		}
		fmt.Fprintf(r.Stderr, "Error: %s\n", err)
		return 1
	}

	if command.HelpOnly {
		fmt.Fprint(r.Stdout, command.Usage)
		return 0
	}

	if command.Name == "init" {
		if err := r.executeInit(*configPath, command); err != nil {
			fmt.Fprintf(r.Stderr, "Error: %s\n", err)
			return 1
		}
		return 0
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(r.Stderr, err.Error())
		return 2
	}

	if err := r.execute(cfg, command); err != nil {
		fmt.Fprintf(r.Stderr, "Error: %s\n", err)
		return 1
	}
	return 0
}

func (r Runner) executeInit(configPath string, command Command) error {
	repoRoot, err := os.Getwd()
	if err != nil {
		return err
	}
	result, err := bootstrap.Init(bootstrap.Options{
		RepoRoot:    repoRoot,
		ConfigPath:  configPath,
		Planner:     command.Planner,
		Repo:        command.Repo,
		Team:        command.Team,
		TaskCommand: command.TaskCommand,
		Force:       command.Force,
	})
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(r.Stdout, "Initialized repo-local AgentQ scaffold."); err != nil {
		return err
	}
	for _, group := range []struct {
		label string
		items []string
	}{
		{label: "Created", items: result.Created},
		{label: "Updated", items: result.Updated},
		{label: "Skipped", items: result.Skipped},
	} {
		if len(group.items) == 0 {
			continue
		}
		if _, err := fmt.Fprintf(r.Stdout, "%s:\n", group.label); err != nil {
			return err
		}
		for _, item := range group.items {
			if _, err := fmt.Fprintf(r.Stdout, "  - %s\n", item); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r Runner) execute(cfg *config.AppConfig, command Command) error {
	switch command.Name {
	case "native init":
		result, err := native.Init(cfg.Taskwarrior.Workdir)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Initialized native store at %s\n", result.DBPath)
		return err
	case "native plan add":
		nativeStore, err := native.Open(cfg.Taskwarrior.Workdir)
		if err != nil {
			return err
		}
		plan, err := nativeStore.AddPlan(command.Ref, command.Title, command.Status)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Added native plan %s (%s)\n", plan.Ref, plan.DocPath)
		return err
	case "native task add":
		nativeStore, err := native.Open(cfg.Taskwarrior.Workdir)
		if err != nil {
			return err
		}
		task, err := nativeStore.AddTask(native.TaskInput{
			Ref:       command.Ref,
			Title:     command.Title,
			Status:    command.Status,
			ExecState: command.ExecState,
			PlanRef:   command.PlanRef,
		})
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Added native task %s (%s)\n", task.Ref, task.DocPath)
		return err
	case "native doc init":
		nativeStore, err := native.Open(cfg.Taskwarrior.Workdir)
		if err != nil {
			return err
		}
		switch command.Target {
		case "plan":
			plan, err := nativeStore.GetPlan(command.Ref)
			if err != nil {
				return err
			}
			path, err := native.WritePlanDoc(plan, nativeStore.Layout.RepoRoot, command.Force)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(r.Stdout, "Initialized %s\n", path)
			return err
		case "task":
			task, err := nativeStore.GetTask(command.Ref)
			if err != nil {
				return err
			}
			path, err := native.WriteTaskDoc(task, nativeStore.Layout.RepoRoot, command.Force)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(r.Stdout, "Initialized %s\n", path)
			return err
		default:
			return fmt.Errorf("unsupported native doc target %q", command.Target)
		}
	case "native git capture":
		nativeStore, err := native.Open(cfg.Taskwarrior.Workdir)
		if err != nil {
			return err
		}
		snapshot, err := native.CaptureGitState(nativeStore.Layout.RepoRoot, native.GitCaptureOptions{
			Branch: command.Branch,
			Base:   command.BaseBranch,
		})
		if err != nil {
			return err
		}
		snapshot, err = nativeStore.SaveGitSnapshot(command.Ref, snapshot)
		if err != nil {
			return err
		}
		task, err := nativeStore.GetTask(command.Ref)
		if err != nil {
			return err
		}
		path, err := native.SyncTaskDoc(task, snapshot, nativeStore.Layout.RepoRoot)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Captured git metadata for %s and synced %s\n", task.Ref, path)
		return err
	case "native import taskwarrior":
		nativeStore, err := native.Open(cfg.Taskwarrior.Workdir)
		if err != nil {
			return err
		}
		store := taskwarrior.NewStore(cfg.Taskwarrior)
		tasks, err := store.ListAgentQTasks()
		if err != nil {
			return err
		}
		result, err := shadow.ImportTaskwarrior(nativeStore, tasks)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(
			r.Stdout,
			"Imported Taskwarrior tasks: created=%d updated=%d dependencies=%d docs=%d\n",
			result.Created,
			result.Updated,
			result.Dependencies,
			result.DocsSynced,
		)
		return err
	}

	store := taskwarrior.NewStore(cfg.Taskwarrior)

	switch command.Name {
	case "list":
		return printRows(r.Stdout, store, command.Wide)
	case "graph tasks":
		tasks, err := store.ListAgentQTasks()
		if err != nil {
			return err
		}
		path, err := taskgraph.WriteMarkdown(tasks, cfg.Taskwarrior.Workdir, command.Output, command.IncludeCompleted)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Wrote %s\n", path)
		return err
	case "doc init":
		task, err := store.RequireRef(command.Ref)
		if err != nil {
			return err
		}
		path, err := documents.InitDoc(task, cfg.Taskwarrior.Workdir, command.Force)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Initialized %s\n", path)
		return err
	case "start":
		task, err := store.SetStarted(command.Ref, command.Value)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Started %s\n", task.Ref())
		return err
	case "block":
		task, err := store.SetBlocked(command.Ref, command.Value)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Blocked %s\n", task.Ref())
		return err
	case "pr":
		task, err := store.SetPR(command.Ref, command.Value)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Attached PR to %s\n", task.Ref())
		return err
	case "done":
		task, err := store.SetDone(command.Ref)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Completed %s\n", task.Ref())
		return err
	case "doctor":
		issues, err := store.Doctor()
		if err != nil {
			return err
		}
		if len(issues) == 0 {
			_, err = fmt.Fprintln(r.Stdout, "Doctor is clean.")
			return err
		}
		for _, issue := range issues {
			if _, err := fmt.Fprintln(r.Stdout, issue); err != nil {
				return err
			}
		}
		return fmt.Errorf("doctor found %d issue(s)", len(issues))
	case "publish":
		plannerClient, err := plannerFromConfig(cfg)
		if err != nil {
			return err
		}
		task, err := store.RequireRef(command.Ref)
		if err != nil {
			return err
		}
		if task.Mode() != "draft" {
			return fmt.Errorf("task %s is not a draft task", command.Ref)
		}
		item, err := plannerClient.CreateFromDraft(task)
		if err != nil {
			return err
		}
		published, err := store.PromoteDraft(command.Ref, item)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Published %s\n", published.UID())
		return err
	case "sync pull":
		plannerClient, err := plannerFromConfig(cfg)
		if err != nil {
			return err
		}
		result, err := syncPull(plannerClient, store)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(
			r.Stdout,
			"Pull complete: created=%d updated=%d completed=%d skipped_closed=%d\n",
			result.created,
			result.updated,
			result.completed,
			result.skippedClosed,
		)
		return err
	case "sync push":
		plannerClient, err := plannerFromConfig(cfg)
		if err != nil {
			return err
		}
		result, err := syncPush(plannerClient, store)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(r.Stdout, "Push complete: pushed=%d failed=%d\n", result.pushed, result.failed)
		return err
	default:
		return fmt.Errorf("unsupported command %q", command.Name)
	}
}

func plannerFromConfig(cfg *config.AppConfig) (remotePlanner, error) {
	switch cfg.Planner.Provider {
	case "github":
		if cfg.GitHub == nil {
			return nil, fmt.Errorf("missing [github] configuration for planner provider 'github'")
		}
		return ghplanner.NewClient(*cfg.GitHub), nil
	case "linear":
		return nil, fmt.Errorf(
			"go rewrite loaded planner=%s task_command=%s. command requires remote provider support that is not implemented yet",
			cfg.Planner.Provider,
			strings.Join(cfg.Taskwarrior.Command, " "),
		)
	default:
		return nil, fmt.Errorf("unsupported planner provider %q", cfg.Planner.Provider)
	}
}

func syncPull(plannerClient remotePlanner, store taskwarrior.Store) (pullResult, error) {
	result := pullResult{}
	tasks, err := store.ListAgentQTasks()
	if err != nil {
		return result, err
	}
	localByUID := map[string]taskwarrior.Task{}
	for _, task := range tasks {
		if task.UID() != "" {
			localByUID[task.UID()] = task
		}
	}
	items, err := plannerClient.ListItems()
	if err != nil {
		return result, err
	}
	for _, item := range items {
		current, ok := localByUID[item.UID]
		if !ok {
			if item.RemoteStatus == "done" || item.RemoteStatus == "canceled" {
				result.skippedClosed++
				continue
			}
			if _, err := store.CreateFromRemote(item); err != nil {
				return result, err
			}
			result.created++
			continue
		}
		if _, err := store.UpdateRemoteFields(current, item); err != nil {
			return result, err
		}
		result.updated++
		if (item.RemoteStatus == "done" || item.RemoteStatus == "canceled") && current.Status != "completed" {
			if _, err := store.CompleteUpstreamClosed(item.UID); err != nil {
				return result, err
			}
			result.completed++
		}
	}
	return result, nil
}

func syncPush(plannerClient remotePlanner, store taskwarrior.Store) (pushResult, error) {
	result := pushResult{}
	tasks, err := store.ListAgentQTasks()
	if err != nil {
		return result, err
	}
	for _, task := range tasks {
		flags := task.PushFlags()
		if len(flags) == 0 {
			continue
		}
		remoteStatus := ""
		for _, flag := range []string{"start", "block", "pr", "done"} {
			if !slicesContains(flags, flag) {
				continue
			}
			switch flag {
			case "start":
				if err := plannerClient.TransitionActive(task); err != nil {
					if _, setErr := store.SetLastError(task.UID(), err.Error()); setErr != nil {
						return result, setErr
					}
					result.failed++
					goto nextTask
				}
				remoteStatus = "active"
			case "block":
				if err := plannerClient.TransitionBlocked(task); err != nil {
					if _, setErr := store.SetLastError(task.UID(), err.Error()); setErr != nil {
						return result, setErr
					}
					result.failed++
					goto nextTask
				}
				remoteStatus = "blocked"
			case "pr":
				if _, err := plannerClient.EnsurePRComment(task); err != nil {
					if _, setErr := store.SetLastError(task.UID(), err.Error()); setErr != nil {
						return result, setErr
					}
					result.failed++
					goto nextTask
				}
			case "done":
				if _, err := plannerClient.EnsureClosed(task); err != nil {
					if _, setErr := store.SetLastError(task.UID(), err.Error()); setErr != nil {
						return result, setErr
					}
					result.failed++
					goto nextTask
				}
				remoteStatus = "done"
			}
		}
		if _, err := store.ClearPushState(task.UID(), remoteStatus); err != nil {
			return result, err
		}
		result.pushed++
	nextTask:
	}
	return result, nil
}

func slicesContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func printRows(writer io.Writer, store taskwarrior.Store, wide bool) error {
	rows, err := store.ListRows()
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(writer, "No AgentQ tasks found.")
		return err
	}

	headers := compactListHeaders
	if wide {
		headers = wideListHeaders
	}
	widths := map[string]int{}
	for _, header := range headers {
		widths[header] = len(header)
	}

	values := make([]map[string]string, 0, len(rows))
	for _, row := range rows {
		record := map[string]string{
			"ref":         compactDisplayRef(row.Ref),
			"provider":    row.Provider,
			"mode":        row.Mode,
			"status":      row.Status,
			"exec_state":  row.ExecState,
			"project":     row.Project,
			"milestone":   row.Milestone,
			"doc_status":  row.DocStatus,
			"doc_path":    row.DocPath,
			"description": row.Description,
			"dirty":       row.Dirty,
		}
		values = append(values, record)
		for _, header := range headers {
			if width := len(record[header]); width > widths[header] {
				widths[header] = width
			}
		}
	}

	if _, err := fmt.Fprintln(writer, joinRow(headers, widths)); err != nil {
		return err
	}
	separators := make([]string, 0, len(headers))
	for _, header := range headers {
		separators = append(separators, strings.Repeat("-", widths[header]))
	}
	if _, err := fmt.Fprintln(writer, strings.Join(separators, "  ")); err != nil {
		return err
	}
	for _, row := range values {
		cells := make([]string, 0, len(headers))
		for _, header := range headers {
			cells = append(cells, fmt.Sprintf("%-*s", widths[header], row[header]))
		}
		if _, err := fmt.Fprintln(writer, strings.Join(cells, "  ")); err != nil {
			return err
		}
	}
	return nil
}

var compactListHeaders = []string{"ref", "exec_state", "status", "description"}

var wideListHeaders = []string{
	"ref",
	"provider",
	"mode",
	"status",
	"exec_state",
	"project",
	"milestone",
	"doc_status",
	"doc_path",
	"description",
	"dirty",
}

func compactDisplayRef(ref string) string {
	if remainder, ok := strings.CutPrefix(ref, "github:"); ok {
		if index := strings.LastIndex(remainder, "#"); index > 0 && index < len(remainder)-1 {
			return "gh#" + remainder[index+1:]
		}
		return ref
	}
	if identifier, ok := strings.CutPrefix(ref, "linear:"); ok && strings.TrimSpace(identifier) != "" {
		return "lin#" + identifier
	}
	return ref
}

func joinRow(headers []string, widths map[string]int) string {
	cells := make([]string, 0, len(headers))
	for _, header := range headers {
		cells = append(cells, fmt.Sprintf("%-*s", widths[header], header))
	}
	return strings.Join(cells, "  ")
}

func parseCommand(name string, args []string) (Command, error) {
	switch name {
	case "init":
		return parseInitCommand(args)
	case "list":
		return parseListCommand(args)
	case "publish":
		return parseSingleRefCommand("publish", "usage: agentq publish <ref>\n", args)
	case "start":
		return parseRefWithValueCommand("start", "usage: agentq start <ref> --agent <id>\n", "agent", args)
	case "block":
		return parseRefWithValueCommand("block", "usage: agentq block <ref> --reason <text>\n", "reason", args)
	case "pr":
		return parseRefWithValueCommand("pr", "usage: agentq pr <ref> --url <url>\n", "url", args)
	case "done":
		return parseSingleRefCommand("done", "usage: agentq done <ref>\n", args)
	case "doctor":
		return parseLeafCommand("doctor", "usage: agentq doctor\n", args)
	case "graph":
		return parseGraphCommand(args)
	case "doc":
		return parseDocCommand(args)
	case "sync":
		return parseSyncCommand(args)
	case "native":
		return parseNativeCommand(args)
	default:
		return Command{}, fmt.Errorf("unsupported command %q", name)
	}
}

func parseInitCommand(args []string) (Command, error) {
	usage := "usage: agentq init [--planner <github|linear>] [--repo <owner/repo>] [--team <key>] [--task-command <path>] [--force]\n"
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: "init", Usage: usage, HelpOnly: true}, nil
	}

	command := Command{Name: "init", Usage: usage, Planner: "github"}
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--planner":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Planner = args[index]
		case strings.HasPrefix(argument, "--planner="):
			command.Planner = strings.TrimPrefix(argument, "--planner=")
		case argument == "--repo":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Repo = args[index]
		case strings.HasPrefix(argument, "--repo="):
			command.Repo = strings.TrimPrefix(argument, "--repo=")
		case argument == "--team":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Team = args[index]
		case strings.HasPrefix(argument, "--team="):
			command.Team = strings.TrimPrefix(argument, "--team=")
		case argument == "--task-command":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.TaskCommand = args[index]
		case strings.HasPrefix(argument, "--task-command="):
			command.TaskCommand = strings.TrimPrefix(argument, "--task-command=")
		case argument == "--force":
			command.Force = true
		default:
			return Command{}, &usageError{Usage: usage}
		}
	}
	if command.Planner != "github" && command.Planner != "linear" {
		return Command{}, &usageError{Usage: usage}
	}
	return command, nil
}

func parseLeafCommand(name, usage string, args []string) (Command, error) {
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: name, Usage: usage, HelpOnly: true}, nil
	}
	if len(args) != 0 {
		return Command{}, &usageError{Usage: usage}
	}
	return Command{Name: name, Usage: usage}, nil
}

func parseListCommand(args []string) (Command, error) {
	usage := "usage: agentq list [--wide]\n"
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: "list", Usage: usage, HelpOnly: true}, nil
	}
	command := Command{Name: "list", Usage: usage}
	for _, argument := range args {
		switch argument {
		case "--wide":
			command.Wide = true
		default:
			return Command{}, &usageError{Usage: usage}
		}
	}
	return command, nil
}

func parseSingleRefCommand(name, usage string, args []string) (Command, error) {
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: name, Usage: usage, HelpOnly: true}, nil
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return Command{}, &usageError{Usage: usage}
	}
	return Command{Name: name, Usage: usage, Ref: args[0]}, nil
}

func parseRefWithValueCommand(name, usage, flagName string, args []string) (Command, error) {
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: name, Usage: usage, HelpOnly: true}, nil
	}

	var ref string
	var value string
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--"+flagName:
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			value = args[index]
		case strings.HasPrefix(argument, "--"+flagName+"="):
			value = strings.TrimPrefix(argument, "--"+flagName+"=")
		case strings.HasPrefix(argument, "-"):
			return Command{}, &usageError{Usage: usage}
		default:
			if ref != "" {
				return Command{}, &usageError{Usage: usage}
			}
			ref = argument
		}
	}

	if ref == "" || strings.TrimSpace(value) == "" {
		return Command{}, &usageError{Usage: usage}
	}
	return Command{Name: name, Usage: usage, Ref: ref, Value: value}, nil
}

func parseGraphCommand(args []string) (Command, error) {
	usage := "usage: agentq graph tasks [--output <path>] [--include-completed]\n"
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: "graph tasks", Usage: usage, HelpOnly: true}, nil
	}
	if len(args) == 0 || args[0] != "tasks" {
		return Command{}, &usageError{Usage: usage}
	}

	command := Command{Name: "graph tasks", Usage: usage}
	for index := 1; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--include-completed":
			command.IncludeCompleted = true
		case argument == "--output":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Output = args[index]
		case strings.HasPrefix(argument, "--output="):
			command.Output = strings.TrimPrefix(argument, "--output=")
		default:
			return Command{}, &usageError{Usage: usage}
		}
	}
	return command, nil
}

func parseDocCommand(args []string) (Command, error) {
	usage := "usage: agentq doc init <ref> [--force]\n"
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: "doc init", Usage: usage, HelpOnly: true}, nil
	}
	if len(args) == 0 || args[0] != "init" {
		return Command{}, &usageError{Usage: usage}
	}

	command := Command{Name: "doc init", Usage: usage}
	for index := 1; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--force":
			command.Force = true
		case strings.HasPrefix(argument, "-"):
			return Command{}, &usageError{Usage: usage}
		default:
			if command.Ref != "" {
				return Command{}, &usageError{Usage: usage}
			}
			command.Ref = argument
		}
	}
	if command.Ref == "" {
		return Command{}, &usageError{Usage: usage}
	}
	return command, nil
}

func parseSyncCommand(args []string) (Command, error) {
	usage := "usage: agentq sync {pull|push}\n"
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: "sync", Usage: usage, HelpOnly: true}, nil
	}
	if len(args) != 1 {
		return Command{}, &usageError{Usage: usage}
	}
	if args[0] != "pull" && args[0] != "push" {
		return Command{}, &usageError{Usage: usage}
	}
	return Command{Name: "sync " + args[0], Usage: usage}, nil
}

func parseNativeCommand(args []string) (Command, error) {
	usage := `usage:
  agentq native init
  agentq native plan add <ref> --title <title> [--status <status>]
  agentq native task add <ref> --title <title> [--plan <plan-ref>] [--status <status>] [--exec-state <state>]
  agentq native doc init {plan|task} <ref> [--force]
  agentq native git capture <ref> [--branch <branch>] [--base <branch>]
  agentq native import taskwarrior
`
	if len(args) == 1 && args[0] == "--help" {
		return Command{Name: "native init", Usage: usage, HelpOnly: true}, nil
	}
	if len(args) == 1 && args[0] == "init" {
		return Command{Name: "native init", Usage: usage}, nil
	}
	if len(args) >= 2 && args[0] == "plan" && args[1] == "add" {
		return parseNativePlanAdd(usage, args[2:])
	}
	if len(args) >= 2 && args[0] == "task" && args[1] == "add" {
		return parseNativeTaskAdd(usage, args[2:])
	}
	if len(args) >= 2 && args[0] == "doc" && args[1] == "init" {
		return parseNativeDocInit(usage, args[2:])
	}
	if len(args) >= 2 && args[0] == "git" && args[1] == "capture" {
		return parseNativeGitCapture(usage, args[2:])
	}
	if len(args) == 2 && args[0] == "import" && args[1] == "taskwarrior" {
		return Command{Name: "native import taskwarrior", Usage: usage}, nil
	}
	return Command{}, &usageError{Usage: usage}
}

func parseNativePlanAdd(usage string, args []string) (Command, error) {
	command := Command{Name: "native plan add", Usage: usage, Status: "draft"}
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--title":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Title = args[index]
		case strings.HasPrefix(argument, "--title="):
			command.Title = strings.TrimPrefix(argument, "--title=")
		case argument == "--status":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Status = args[index]
		case strings.HasPrefix(argument, "--status="):
			command.Status = strings.TrimPrefix(argument, "--status=")
		case strings.HasPrefix(argument, "-"):
			return Command{}, &usageError{Usage: usage}
		default:
			if command.Ref != "" {
				return Command{}, &usageError{Usage: usage}
			}
			command.Ref = argument
		}
	}
	if command.Ref == "" || strings.TrimSpace(command.Title) == "" {
		return Command{}, &usageError{Usage: usage}
	}
	return command, nil
}

func parseNativeTaskAdd(usage string, args []string) (Command, error) {
	command := Command{Name: "native task add", Usage: usage, Status: "pending", ExecState: "queued"}
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--title":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Title = args[index]
		case strings.HasPrefix(argument, "--title="):
			command.Title = strings.TrimPrefix(argument, "--title=")
		case argument == "--plan":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.PlanRef = args[index]
		case strings.HasPrefix(argument, "--plan="):
			command.PlanRef = strings.TrimPrefix(argument, "--plan=")
		case argument == "--status":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Status = args[index]
		case strings.HasPrefix(argument, "--status="):
			command.Status = strings.TrimPrefix(argument, "--status=")
		case argument == "--exec-state":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.ExecState = args[index]
		case strings.HasPrefix(argument, "--exec-state="):
			command.ExecState = strings.TrimPrefix(argument, "--exec-state=")
		case strings.HasPrefix(argument, "-"):
			return Command{}, &usageError{Usage: usage}
		default:
			if command.Ref != "" {
				return Command{}, &usageError{Usage: usage}
			}
			command.Ref = argument
		}
	}
	if command.Ref == "" || strings.TrimSpace(command.Title) == "" {
		return Command{}, &usageError{Usage: usage}
	}
	return command, nil
}

func parseNativeDocInit(usage string, args []string) (Command, error) {
	command := Command{Name: "native doc init", Usage: usage}
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--force":
			command.Force = true
		case strings.HasPrefix(argument, "-"):
			return Command{}, &usageError{Usage: usage}
		default:
			if command.Target == "" {
				command.Target = argument
				continue
			}
			if command.Ref != "" {
				return Command{}, &usageError{Usage: usage}
			}
			command.Ref = argument
		}
	}
	if (command.Target != "plan" && command.Target != "task") || command.Ref == "" {
		return Command{}, &usageError{Usage: usage}
	}
	return command, nil
}

func parseNativeGitCapture(usage string, args []string) (Command, error) {
	command := Command{Name: "native git capture", Usage: usage, BaseBranch: "main"}
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--branch":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.Branch = args[index]
		case strings.HasPrefix(argument, "--branch="):
			command.Branch = strings.TrimPrefix(argument, "--branch=")
		case argument == "--base":
			index++
			if index >= len(args) {
				return Command{}, &usageError{Usage: usage}
			}
			command.BaseBranch = args[index]
		case strings.HasPrefix(argument, "--base="):
			command.BaseBranch = strings.TrimPrefix(argument, "--base=")
		case strings.HasPrefix(argument, "-"):
			return Command{}, &usageError{Usage: usage}
		default:
			if command.Ref != "" {
				return Command{}, &usageError{Usage: usage}
			}
			command.Ref = argument
		}
	}
	if command.Ref == "" {
		return Command{}, &usageError{Usage: usage}
	}
	return command, nil
}

func rootUsage() string {
	return `usage: agentq [--config <path>] {init,list,graph,doc,publish,start,block,pr,done,doctor,sync,native} ...

commands:
  init
  list
  graph tasks
  doc init
  publish
  start
  block
  pr
  done
  doctor
  sync pull
  sync push
  native init
  native plan add
  native task add
  native doc init
  native git capture
  native import taskwarrior
`
}
