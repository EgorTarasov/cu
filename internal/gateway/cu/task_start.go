package cu

import (
	"context"
	"fmt"
	"net/http"
)

// StartTask moves a task from backlog to in-progress; this is what the
// "Начать задание" button does and it reveals the task text and attachments.
func (c *Client) StartTask(ctx context.Context, taskID int) error {
	return c.sendJSON(ctx, http.MethodPut, fmt.Sprintf(TaskStartEndpoint, taskID), struct{}{})
}
