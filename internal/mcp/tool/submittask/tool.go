package submittask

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
	TaskID      int      `json:"task_id" jsonschema:"Task ID (found in deadlines or grades output)"`
	SolutionURL string   `json:"solution_url,omitempty" jsonschema:"Link to the solution (repository, document)"`
	Files       []string `json:"files,omitempty" jsonschema:"Absolute paths of local files to upload"`
	Confirm     bool     `json:"confirm" jsonschema:"Must be true. The saved solution replaces the previous one and is visible to the reviewer"`
}

var Definition = &mcp.Tool{
	Name:        "submit_task_solution",
	Description: "Upload files and/or a link and save them as the solution of a started task. Replaces the previous solution; requires confirm=true",
}

func NewHandler(lms taskUC.LMSClient) func(context.Context, *mcp.CallToolRequest, Input) (*mcp.CallToolResult, any, error) {
	uc := taskUC.New(lms)

	return func(ctx context.Context, _ *mcp.CallToolRequest, in Input) (*mcp.CallToolResult, any, error) {
		if !in.Confirm {
			return textResult("Not saved: set confirm=true. The solution replaces the previous one and is visible to the reviewer."), nil, nil
		}

		out, err := uc.Submit(ctx, model.TaskSubmitInput{TaskID: in.TaskID, SolutionURL: in.SolutionURL, Files: in.Files})
		if errors.Is(err, taskUC.ErrEmptySolution) || errors.Is(err, taskUC.ErrNotSubmittable) {
			return textResult(fmt.Sprintf("Not saved: %v", err)), nil, nil
		}

		if err != nil {
			return textResult(fmt.Sprintf("Error: %v", err)), nil, nil
		}

		var b strings.Builder
		fmt.Fprintf(&b, "Saved solution for %s\n", out.ExerciseName)

		if out.SolutionURL != "" {
			fmt.Fprintf(&b, "- link: %s\n", out.SolutionURL)
		}

		for _, f := range out.Uploaded {
			fmt.Fprintf(&b, "- file: %s\n", f)
		}

		return textResult(b.String()), nil, nil
	}
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}
}
