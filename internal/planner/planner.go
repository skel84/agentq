package planner

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type RemoteItem struct {
	UID           string
	Provider      string
	RemoteKey     string
	LocalProject  string
	Title         string
	URL           string
	RemoteStatus  string
	UpdatedAt     time.Time
	Fingerprint   string
	Labels        []string
	Assignee      string
	ProjectName   string
	CycleName     string
	MilestoneName string
}

func ParseISODate(value string) (time.Time, error) {
	return time.Parse(time.RFC3339, strings.ReplaceAll(value, "Z", "+00:00"))
}

func FingerprintRemoteFields(payload map[string]any) string {
	body, _ := json.Marshal(payload)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func ParseGitHubRemoteKey(remoteKey string) (string, int, error) {
	repo, numberText, ok := strings.Cut(remoteKey, "#")
	if !ok || strings.TrimSpace(repo) == "" || strings.TrimSpace(numberText) == "" {
		return "", 0, fmt.Errorf("invalid GitHub remote key: %s", remoteKey)
	}
	var number int
	if _, err := fmt.Sscanf(numberText, "%d", &number); err != nil {
		return "", 0, fmt.Errorf("invalid GitHub remote key: %s", remoteKey)
	}
	return repo, number, nil
}
