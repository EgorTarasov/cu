package downloadtask

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/EgorTarasov/cu/internal/model"
	taskUC "github.com/EgorTarasov/cu/internal/usecase/task"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Input struct {
	TaskID int    `json:"task_id" jsonschema:"Task ID (found in deadlines or grades output)"`
	Path   string `json:"path" jsonschema:"Directory to save files to"`
	Start  bool   `json:"start,omitempty" jsonschema:"Press 'Начать задание' if the task is not started yet. Changes the task state in the LMS; the text and files are hidden until then"`
}

var Definition = &mcp.Tool{
	Name:        "download_task",
	Description: "Save the task text (task.md) and attached files. Starts a not-yet-started task only when start=true",
}

func NewHandler(lms taskUC.LMSClient) func(context.Context, *mcp.CallToolRequest, Input) (*mcp.CallToolResult, any, error) {
	uc := taskUC.New(lms)

	return func(ctx context.Context, _ *mcp.CallToolRequest, in Input) (*mcp.CallToolResult, any, error) {
		out, err := uc.Download(ctx, model.TaskDownloadInput{TaskID: in.TaskID, Dir: in.Path, Start: in.Start})
		if errors.Is(err, taskUC.ErrNotStarted) {
			return textResult("Task is not started, so its text and files are hidden. Call again with start=true to start it (changes its state in the LMS)."), nil, nil
		}

		if err != nil {
			return textResult(fmt.Sprintf("Error: %v", err)), nil, nil
		}

		var b strings.Builder
		if out.Started {
			b.WriteString("Task started.\n")
		}

		fmt.Fprintf(&b, "%s -> %s\n", out.ExerciseName, out.Dir)

		for _, f := range out.Files {
			fmt.Fprintf(&b, "- %s\n", f)
		}

		return textResult(b.String()), nil, nil
	}
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}
}
