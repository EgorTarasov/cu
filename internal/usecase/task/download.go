package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/EgorTarasov/cu/internal/gateway/cu"
	"github.com/EgorTarasov/cu/internal/model"
)

const backlogState = "backlog"

var ErrNotStarted = errors.New("task is not started: its text and files are hidden until it is started")

var unsafeName = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)

// Download saves the task text and attachments. A backlog task is started only when in.Start is set.
func (uc *UseCase) Download(ctx context.Context, in model.TaskDownloadInput) (*model.TaskDownloadOutput, error) {
	t, err := uc.lms.GetTask(ctx, in.TaskID)
	if err != nil {
		return nil, fmt.Errorf("fetching task %d: %w", in.TaskID, err)
	}

	started := false

	if t.State == backlogState {
		if !in.Start {
			return nil, ErrNotStarted
		}

		if err = uc.lms.StartTask(ctx, in.TaskID); err != nil {
			return nil, fmt.Errorf("starting task %d: %w", in.TaskID, err)
		}

		started = true

		if t, err = uc.lms.GetTask(ctx, in.TaskID); err != nil {
			return nil, fmt.Errorf("fetching task %d after start: %w", in.TaskID, err)
		}
	}

	dir := filepath.Join(in.Dir, fmt.Sprintf("%d-%s", in.TaskID, slug(t.Exercise.Name)))
	if err = os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("creating %s: %w", dir, err)
	}

	out := &model.TaskDownloadOutput{
		ExerciseName: t.Exercise.Name,
		Dir:          dir,
		Description:  renderDescription(t.Exercise.ViewContent),
		Started:      started,
	}

	if text := renderDescription(t.Exercise.ViewContent); text != "" {
		path := filepath.Join(dir, "task.md")
		if err = os.WriteFile(path, []byte(text), 0o600); err != nil {
			return nil, fmt.Errorf("writing %s: %w", path, err)
		}

		out.Files = append(out.Files, path)
	}

	for _, att := range t.Exercise.Attachments {
		path, dErr := uc.lms.DownloadAttachment(ctx, att, dir)
		if dErr != nil {
			return out, fmt.Errorf("downloading %q: %w", att.Name, dErr)
		}

		out.Files = append(out.Files, path)
	}

	if t.Solution != nil {
		files, sErr := uc.saveSolution(ctx, t.Solution, filepath.Join(dir, "solution"))
		out.Files = append(out.Files, files...)

		if sErr != nil {
			return out, sErr
		}
	}

	return out, nil
}

func (uc *UseCase) saveSolution(ctx context.Context, sol *cu.Solution, dir string) ([]string, error) {
	var files []string

	if sol.SolutionURL == "" && len(sol.Attachments) == 0 {
		return nil, nil
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("creating %s: %w", dir, err)
	}

	if sol.SolutionURL != "" {
		path := filepath.Join(dir, "solution-url.txt")
		if err := os.WriteFile(path, []byte(sol.SolutionURL+"\n"), 0o600); err != nil {
			return files, fmt.Errorf("writing %s: %w", path, err)
		}

		files = append(files, path)
	}

	for _, att := range sol.Attachments {
		path, err := uc.lms.DownloadAttachment(ctx, att, dir)
		if err != nil {
			return files, fmt.Errorf("downloading solution file %q: %w", att.Name, err)
		}

		files = append(files, path)
	}

	return files, nil
}

var (
	blockEnd = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</li>|</div>|</h[1-6]>`)
	anyTag   = regexp.MustCompile(`<[^>]*>`)
)

// renderDescription turns the exercise viewContent ({"description": "<html>"}) into plain text.
func renderDescription(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}

	var doc struct {
		Description string `json:"description"`
	}

	if json.Unmarshal([]byte(raw), &doc) != nil {
		return strings.TrimSpace(raw)
	}

	text := blockEnd.ReplaceAllString(doc.Description, "\n")
	text = html.UnescapeString(anyTag.ReplaceAllString(text, ""))

	return strings.TrimSpace(text)
}

func slug(s string) string {
	s = strings.Trim(unsafeName.ReplaceAllString(strings.TrimSpace(s), "-"), "-")
	if s == "" {
		return "task"
	}

	return s
}
