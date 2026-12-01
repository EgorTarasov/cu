package cu

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUploadAndSubmitSolution(t *testing.T) {
	var (
		storageHeaders http.Header
		storageBody    []byte
		storageCookie  bool
		submitBody     SolutionInput
		startBody      string
		submitCT       string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/micro-lms/content/upload-link":
			q := r.URL.Query()
			assert.Equal(t, "tasks/42/solutions", q.Get("directory"))
			assert.Equal(t, "report.pdf", q.Get("filename"))
			assert.Equal(t, "application/pdf", q.Get("contentType"))
			_ = json.NewEncoder(w).Encode(UploadLink{
				URL:      "http://" + r.Host + "/storage/obj",
				Filename: "tasks/42/solutions/report.pdf",
				Version:  "v1",
			})
		case r.URL.Path == "/storage/obj" && r.Method == http.MethodPut:
			storageHeaders = r.Header.Clone()
			_, storageCookie = firstCookie(r)
			storageBody, _ = io.ReadAll(r.Body)
		case r.URL.Path == "/api/micro-lms/tasks/42/submit" && r.Method == http.MethodPut:
			submitCT = r.Header.Get("Content-Type")
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&submitBody))
		case r.URL.Path == "/api/micro-lms/tasks/42/start" && r.Method == http.MethodPut:
			b, _ := io.ReadAll(r.Body)
			startBody = string(b)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient("secret")
	c.setBaseURL(srv.URL)

	path := filepath.Join(t.TempDir(), "report.pdf")
	require.NoError(t, os.WriteFile(path, []byte("%PDF-data"), 0o600))

	content, err := c.UploadSolutionFile(context.Background(), 42, path)
	require.NoError(t, err)
	require.Equal(t, &SolutionContent{
		Version: "v1", Filename: "tasks/42/solutions/report.pdf",
		Name: "report.pdf", MediaType: "file", Length: 9,
	}, content)
	require.Equal(t, "%PDF-data", string(storageBody))
	require.Equal(t, "v1", storageHeaders.Get("X-Amz-Meta-Version"))
	require.Equal(t, "inline", storageHeaders.Get("Content-Disposition"))
	require.False(t, storageCookie, "LMS cookie must not reach object storage")

	require.NoError(t, c.SubmitSolution(context.Background(), 42, SolutionInput{
		SolutionURL: "https://git.example/x",
		Attachments: []SolutionContent{*content},
	}))
	require.Equal(t, "application/json", submitCT)
	require.Equal(t, "https://git.example/x", submitBody.SolutionURL)
	require.Equal(t, []SolutionContent{*content}, submitBody.Attachments)

	require.NoError(t, c.StartTask(context.Background(), 42))
	require.JSONEq(t, "{}", startBody)
}

func firstCookie(r *http.Request) (*http.Cookie, bool) {
	cs := r.Cookies()
	if len(cs) == 0 {
		return nil, false
	}

	return cs[0], true
}

func TestUploadSolutionFileSendsBareContentType(t *testing.T) {
	var gotType string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/micro-lms/content/upload-link" {
			gotType = r.URL.Query().Get("contentType")
			_ = json.NewEncoder(w).Encode(UploadLink{URL: "http://" + r.Host + "/s", Filename: "f", Version: "v"})

			return
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("secret")
	c.setBaseURL(srv.URL)

	for name, want := range map[string]string{
		"notes.txt":   "text/plain",
		"report.pdf":  "application/pdf",
		"data.bin123": "application/octet-stream",
	} {
		path := filepath.Join(t.TempDir(), name)
		require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))

		_, err := c.UploadSolutionFile(context.Background(), 1, path)
		require.NoError(t, err)
		require.Equal(t, want, gotType, name)
	}
}
