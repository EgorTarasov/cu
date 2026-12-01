package cu

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultContentType = "application/octet-stream"
	mediaFile          = "file"
)

// GetUploadLink asks the LMS for a pre-signed upload URL inside the given storage directory.
func (c *Client) GetUploadLink(ctx context.Context, directory, filename, contentType string) (*UploadLink, error) {
	params := url.Values{}
	params.Add("directory", directory)
	params.Add("filename", filename)
	params.Add("contentType", contentType)

	return doJSON[UploadLink](ctx, c, UploadLinkEndpoint+"?"+params.Encode())
}

// UploadSolutionFile uploads a local file to the task's solutions directory and returns
// the reference that SubmitSolution expects.
func (c *Client) UploadSolutionFile(ctx context.Context, taskID int, path string) (*SolutionContent, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	name := filepath.Base(path)

	contentType := contentTypeOf(name)

	link, err := c.GetUploadLink(ctx, fmt.Sprintf("tasks/%d/solutions", taskID), name, contentType)
	if err != nil {
		return nil, fmt.Errorf("getting upload link for %s: %w", name, err)
	}

	// The pre-signed URL points to object storage: no LMS cookie must be sent there.
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, link.URL, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("creating upload request: %w", err)
	}

	disposition := fmt.Sprintf("attachment; filename=%q", url.PathEscape(name))
	if contentType == "application/pdf" {
		disposition = "inline"
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Content-Disposition", disposition)
	req.Header.Set("X-Amz-Meta-Version", link.Version)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("uploading %s: %w", name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512)) //nolint:mnd // error excerpt only

		return nil, fmt.Errorf("uploading %s: HTTP %d: %s", name, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return &SolutionContent{
		Version:   link.Version,
		Filename:  link.Filename,
		Name:      name,
		MediaType: mediaTypeOf(contentType),
		Length:    int64(len(data)),
	}, nil
}

// SubmitSolution saves the solution ("Сохранить решение"). It replaces the previous solution entirely.
func (c *Client) SubmitSolution(ctx context.Context, taskID int, in SolutionInput) error {
	if in.Attachments == nil {
		in.Attachments = []SolutionContent{}
	}

	return c.sendJSON(ctx, http.MethodPut, fmt.Sprintf(TaskSubmitEndpoint, taskID), in)
}

// contentTypeOf returns the bare media type: upload-link answers 400 to parameters
// such as "; charset=utf-8", which mime.TypeByExtension adds for text types.
func contentTypeOf(name string) string {
	byExt := mime.TypeByExtension(filepath.Ext(name))
	if byExt == "" {
		return defaultContentType
	}

	mediaType, _, err := mime.ParseMediaType(byExt)
	if err != nil {
		return defaultContentType
	}

	return mediaType
}

func mediaTypeOf(contentType string) string {
	switch {
	case strings.HasPrefix(contentType, "image"):
		return "image"
	case strings.HasPrefix(contentType, "video"):
		return "video"
	case strings.HasPrefix(contentType, "audio"):
		return "audio"
	default:
		return mediaFile
	}
}
