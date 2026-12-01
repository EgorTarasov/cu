package task

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/EgorTarasov/cu/internal/gateway/cu"
	"github.com/EgorTarasov/cu/internal/model"
)

var (
	ErrEmptySolution  = errors.New("nothing to submit: pass a solution URL and/or at least one file")
	ErrNotSubmittable = errors.New("task does not accept a solution in its current state")
)

// Submit uploads the files and saves them, together with the optional link, as the task solution.
// The saved solution replaces the previous one entirely; it can be changed again until the deadline.
func (uc *UseCase) Submit(ctx context.Context, in model.TaskSubmitInput) (*model.TaskSubmitOutput, error) {
	if in.SolutionURL == "" && len(in.Files) == 0 {
		return nil, ErrEmptySolution
	}

	t, err := uc.lms.GetTask(ctx, in.TaskID)
	if err != nil {
		return nil, fmt.Errorf("fetching task %d: %w", in.TaskID, err)
	}

	switch model.TaskState(t.State) {
	case model.TaskBacklog:
		return nil, fmt.Errorf("%w: task is not started yet (start it first)", ErrNotSubmittable)
	case model.TaskEvaluated, model.TaskFailed:
		return nil, fmt.Errorf("%w: state is %s", ErrNotSubmittable, t.State)
	case model.TaskInProgress, model.TaskSubmitted:
	}

	attachments := make([]cu.SolutionContent, 0, len(in.Files))
	uploaded := make([]string, 0, len(in.Files))

	for _, path := range in.Files {
		content, uErr := uc.lms.UploadSolutionFile(ctx, in.TaskID, path)
		if uErr != nil {
			return nil, fmt.Errorf("uploading %s: %w", path, uErr)
		}

		attachments = append(attachments, *content)
		uploaded = append(uploaded, filepath.Base(path))
	}

	if err = uc.lms.SubmitSolution(ctx, in.TaskID, cu.SolutionInput{
		SolutionURL: in.SolutionURL,
		Attachments: attachments,
	}); err != nil {
		return nil, fmt.Errorf("saving solution for task %d: %w", in.TaskID, err)
	}

	return &model.TaskSubmitOutput{
		ExerciseName: t.Exercise.Name,
		SolutionURL:  in.SolutionURL,
		Uploaded:     uploaded,
	}, nil
}
