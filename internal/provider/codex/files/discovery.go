package files

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	locatorpath "github.com/yaleh/meta-cc/internal/locator/path"
	"github.com/yaleh/meta-cc/internal/parser"
	"github.com/yaleh/meta-cc/internal/provider/codex/store"
)

// RolloutRoot is one rollout tree to scan: Path is the directory and
// Archived is stamped onto every session found beneath it.
type RolloutRoot struct {
	Path     string
	Archived bool
}

// DiscoverRolloutSessions is the metadata-light fallback used when no
// compatible state_N.sqlite exists. It reads only the first session_meta line
// from each rollout and never infers a cwd, preventing cross-project leakage.
func DiscoverRolloutSessions(roots []RolloutRoot, filter conversation.SessionFilter) ([]conversation.Session, []string, error) {
	var sessions []conversation.Session
	var warnings []string
	for _, root := range roots {
		err := filepath.WalkDir(root.Path, func(path string, entry os.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("codex rollout fallback: cannot inspect %s: %v", path, err))
				return nil
			}
			if entry.IsDir() || filepath.Ext(path) != ".jsonl" {
				return nil
			}
			session, err := rolloutMetadata(path, root.Archived)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("codex rollout fallback: skipped %s: %v", path, err))
				return nil
			}
			if filter.CWD != "" && !locatorpath.WithinProject(session.CWD, filter.CWD) {
				return nil
			}
			sessions = append(sessions, session)
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return nil, warnings, err
		}
	}
	// The CWD boundary was already decided per session above with the shared
	// project-boundary predicate, so the generic backstop must not re-apply
	// its exact string comparison: under the worktree-attribution opt-in an
	// attributed session's CWD is the worktree root, not filter.CWD. Every
	// other filter dimension still applies.
	backstop := filter
	backstop.CWD = ""
	return conversation.ApplyFilter(sessions, backstop), warnings, nil
}

func rolloutMetadata(path string, archived bool) (conversation.Session, error) {
	f, err := os.Open(path)
	if err != nil {
		return conversation.Session{}, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	for {
		line, err := parser.ReadLineBounded(r, 64*1024)
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		var event struct {
			Timestamp string `json:"timestamp"`
			Type      string `json:"type"`
			Payload   struct {
				ID            string `json:"id"`
				CWD           string `json:"cwd"`
				Model         string `json:"model"`
				ModelProvider string `json:"model_provider"`
				Source        string `json:"source"`
			} `json:"payload"`
		}
		if json.Unmarshal(line, &event) != nil || event.Type != "session_meta" {
			continue
		}
		if event.Payload.ID == "" || event.Payload.CWD == "" {
			return conversation.Session{}, fmt.Errorf("session_meta lacks id or cwd")
		}
		stamp, _ := time.Parse(time.RFC3339, event.Timestamp)
		ext, _ := json.Marshal(map[string]string{"rollout_path": path, "source": store.FirstNonEmpty(event.Payload.Source, "cli"), "model_provider": event.Payload.ModelProvider})
		status := "active"
		if archived {
			status = "archived"
		}
		return conversation.Session{
			ID: event.Payload.ID, Provider: conversation.ProviderCodex,
			Title: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), CWD: event.Payload.CWD,
			Model: store.FirstNonEmpty(event.Payload.Model, event.Payload.ModelProvider), ModelProvider: event.Payload.ModelProvider,
			SourceKind: store.FirstNonEmpty(event.Payload.Source, "cli"), Status: status, Archived: archived,
			CreatedAt: stamp.UTC(), UpdatedAt: stamp.UTC(), Lineage: conversation.LineageStatusUnknown, Extensions: ext,
		}, nil
	}
	return conversation.Session{}, fmt.Errorf("no usable session_meta")
}
