package task

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/EgorTarasov/cu/internal/gateway/cu"
	"github.com/EgorTarasov/cu/internal/model"

	"github.com/stretchr/testify/require"
)

type fakeLMS struct {
	task      *cu.Task
	started   bool
	uploaded  []string
	submitted *cu.SolutionInput
}

func (f *fakeLMS) GetTask(context.Context, int) (*cu.Task, error) {
	if f.started {
		f.task.State = "inProgress"
	}

	return f.task, nil
}

func (f *fakeLMS) StartTask(context.Context, int) error { f.started = true; return nil }

func (f *fakeLMS) DownloadAttachment(_ context.Context, att cu.Attachment, dir string) (string, error) {
	p := filepath.Join(dir, att.Name)

	return p, os.WriteFile(p, []byte("x"), 0o600)
}

func (f *fakeLMS) UploadSolutionFile(_ context.Context, _ int, path string) (*cu.SolutionContent, error) {
	f.uploaded = append(f.uploaded, path)

	return &cu.SolutionContent{Name: filepath.Base(path), MediaType: "file"}, nil
}

func (f *fakeLMS) SubmitSolution(_ context.Context, _ int, in cu.SolutionInput) error {
	f.submitted = &in

	return nil
}

func TestSubmitGuards(t *testing.T) {
	for _, state := range []string{"backlog", "evaluated", "failed"} {
		f := &fakeLMS{task: &cu.Task{State: state}}
		_, err := New(f).Submit(context.Background(), model.TaskSubmitInput{TaskID: 1, Files: []string{"a.zip"}})
		require.ErrorIs(t, err, ErrNotSubmittable, state)
		require.Empty(t, f.uploaded, "nothing may be uploaded in state %s", state)
		require.Nil(t, f.submitted)
	}

	idle := &fakeLMS{task: &cu.Task{State: "inProgress"}}
	_, err := New(idle).Submit(context.Background(), model.TaskSubmitInput{TaskID: 1})
	require.ErrorIs(t, err, ErrEmptySolution)
}

func TestSubmitUploadsThenSaves(t *testing.T) {
	f := &fakeLMS{task: &cu.Task{State: "inProgress"}}
	out, err := New(f).Submit(context.Background(), model.TaskSubmitInput{
		TaskID: 1, SolutionURL: "https://x", Files: []string{"/tmp/a.zip", "/tmp/b.pdf"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"a.zip", "b.pdf"}, out.Uploaded)
	require.Equal(t, "https://x", f.submitted.SolutionURL)
	require.Len(t, f.submitted.Attachments, 2)
}

func TestDownloadRequiresStartFlag(t *testing.T) {
	f := &fakeLMS{task: &cu.Task{State: "backlog"}}
	_, err := New(f).Download(context.Background(), model.TaskDownloadInput{TaskID: 1, Dir: t.TempDir()})
	require.ErrorIs(t, err, ErrNotStarted)
	require.False(t, f.started)

	f.task.Exercise.Name = "ДЗ 5"
	f.task.Exercise.ViewContent = `{"description":"<p>Сделать &amp; сдать</p><p>до пятницы</p>"}`
	f.task.Exercise.Attachments = []cu.Attachment{{Name: "task.pdf"}}
	dir := t.TempDir()
	out, err := New(f).Download(context.Background(), model.TaskDownloadInput{TaskID: 1, Dir: dir, Start: true})
	require.NoError(t, err)
	require.True(t, f.started)
	require.True(t, out.Started)

	text, err := os.ReadFile(filepath.Join(out.Dir, "task.md"))
	require.NoError(t, err)
	require.Equal(t, "Сделать & сдать\nдо пятницы", string(text))
	require.FileExists(t, filepath.Join(out.Dir, "task.pdf"))
}
