package model

type TaskSubmitInput struct {
	SolutionURL string
	// Files are local paths; they replace all files of the previous solution.
	Files  []string
	TaskID int
}

type TaskSubmitOutput struct {
	ExerciseName string
	SolutionURL  string
	Uploaded     []string
}
