package shadow

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/skel84/agentq/internal/native"
	"github.com/skel84/agentq/internal/taskwarrior"
)

type ImportResult struct {
	Created      int
	Updated      int
	Dependencies int
	DocsSynced   int
}

func ImportTaskwarrior(store native.Store, tasks []taskwarrior.Task) (ImportResult, error) {
	result := ImportResult{}
	refByUUID := map[string]string{}
	for _, task := range tasks {
		ref := importedRef(task)
		if strings.TrimSpace(task.UUID) != "" {
			refByUUID[task.UUID] = ref
		}
	}

	for _, task := range tasks {
		ref := importedRef(task)
		_, err := store.GetTask(ref)
		exists := err == nil
		if err != nil && !errors.Is(err, native.ErrNotFound) {
			return result, fmt.Errorf("lookup native task %s: %w", ref, err)
		}

		imported, err := store.UpsertTask(native.TaskInput{
			Ref:             ref,
			Title:           task.Description,
			Status:          task.Status,
			ExecState:       importedExecState(task),
			SourceMode:      importedSourceMode(task),
			Provider:        task.AgentQProvider,
			RemoteUID:       task.AgentQUID,
			RemoteKey:       task.AgentQRemoteKey,
			RemoteURL:       task.AgentQRemoteURL,
			PlanningDocPath: task.AgentQDocPath,
			Branch:          task.AgentQBranch,
			PRURL:           task.AgentQPRURL,
		})
		if err != nil {
			return result, fmt.Errorf("upsert native task %s: %w", ref, err)
		}
		if _, err := native.SyncTaskStateDoc(imported, store.Layout.RepoRoot); err != nil {
			return result, fmt.Errorf("sync native task doc %s: %w", ref, err)
		}
		result.DocsSynced++
		if exists {
			result.Updated++
		} else {
			result.Created++
		}
	}

	for _, task := range tasks {
		ref := importedRef(task)
		dependencyRefs := make([]string, 0, len(task.Depends))
		for _, depUUID := range task.Depends {
			if depRef := strings.TrimSpace(refByUUID[depUUID]); depRef != "" {
				dependencyRefs = append(dependencyRefs, depRef)
			}
		}
		if err := store.SetTaskDependencies(ref, dependencyRefs); err != nil {
			return result, fmt.Errorf("set dependencies for %s: %w", ref, err)
		}
		result.Dependencies += len(dependencyRefs)
	}

	return result, nil
}

func importedExecState(task taskwarrior.Task) string {
	if strings.TrimSpace(task.AgentQExecState) != "" {
		return task.AgentQExecState
	}
	if task.Status == "completed" {
		return "done"
	}
	return "queued"
}

func importedSourceMode(task taskwarrior.Task) string {
	if strings.TrimSpace(task.AgentQMode) == "" {
		return "taskwarrior"
	}
	return "taskwarrior-" + strings.TrimSpace(task.AgentQMode)
}

func importedRef(task taskwarrior.Task) string {
	if strings.TrimSpace(task.AgentQLocalRef) != "" {
		return task.AgentQLocalRef
	}
	if task.ID != 0 {
		return strconv.Itoa(task.ID)
	}
	if strings.TrimSpace(task.UUID) != "" {
		return task.UUID
	}
	return task.Ref()
}
