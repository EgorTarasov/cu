package model

type TaskDownloadInput struct {
	// Dir is the parent directory; files go into <Dir>/<task-id>-<slug>/.
	Dir    string
	TaskID int
	// Start allows starting a not-yet-started task, which is needed to see its text and files.
	Start bool
}

type TaskDownloadOutput struct {
	ExerciseName string
	Dir          string
	Description  string
	Files        []string
	Started      bool
}
