package task

import (
	"context"

	"github.com/EgorTarasov/cu/internal/gateway/cu"
)

type LMSClient interface {
	GetTask(ctx context.Context, taskID int) (*cu.Task, error)
	StartTask(ctx context.Context, taskID int) error
	DownloadAttachment(ctx context.Context, att cu.Attachment, destDir string) (string, error)
	UploadSolutionFile(ctx context.Context, taskID int, path string) (*cu.SolutionContent, error)
	SubmitSolution(ctx context.Context, taskID int, in cu.SolutionInput) error
}
