package command

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/EgorTarasov/cu/internal/model"
	"github.com/EgorTarasov/cu/internal/render"
	"github.com/EgorTarasov/cu/internal/usecase/task"

	"github.com/spf13/cobra"
)

var taskCmd = &cobra.Command{
	Use:   "task <task-id>",
	Short: "Show task details",
	Long: `Show detailed information about a specific task (assignment instance).
Task IDs can be found via 'cuni deadlines' or 'cuni grades'.

Examples:
  cuni task 1536681`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ctx := cmd.Context()
		client := mustClient()

		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			exitErrf("Invalid task ID %q: %v", args[0], err)
		}

		uc := task.New(client)
		out, err := uc.Get(ctx, model.TaskGetInput{TaskID: taskID})
		if err != nil {
			exitErrf("Failed to fetch task: %v", err)
		}

		fmt.Printf("Task: %s\n", out.ExerciseName)
		fmt.Printf("Course: %s\n", out.CourseName)
		fmt.Printf("Theme: %s\n", out.ThemeName)
		fmt.Printf("Link: %s\n", out.URL)
		fmt.Println()

		fmt.Printf("State:    %s\n", out.StateLabel)
		fmt.Printf("Score:    %s\n", out.ScoreFormatted)
		fmt.Printf("Activity: %s (%.0f%%)\n", out.ActivityName, out.ActivityWeight)
		fmt.Println()

		fmt.Printf("Deadline: %s (%s left)\n",
			out.Deadline.Format(model.DateTimeFormat),
			out.Deadline.TimeLeft(),
		)
		render.TimeLine(os.Stdout, "Started", out.StartedAt)
		render.TimeLine(os.Stdout, "Submitted", out.SubmitAt)
		render.TimeLine(os.Stdout, "Rejected", out.RejectAt)
		render.TimeLine(os.Stdout, "Evaluated", out.EvaluateAt)
		fmt.Println()

		if out.Reviewer != nil {
			fmt.Printf("Reviewer: %s (%s)\n", out.Reviewer.FullName(), out.Reviewer.Email)
		}

		if out.SolutionURL != "" {
			fmt.Printf("Solution: %s\n", out.SolutionURL)
		}

		fmt.Printf("\nLate days balance: %d\n", out.LateDaysBalance)
	},
}

var (
	taskDownloadDir   string
	taskDownloadStart bool
)

var taskDownloadCmd = &cobra.Command{
	Use:   "download <task-id>",
	Short: "Save task text and attached files",
	Long: `Save the task text (task.md) and attached files into <dir>/<task-id>-<name>/.
The text and files are hidden until the task is started; pass --start to press
"Начать задание" for a task that is not started yet (this changes its state in the LMS).

Examples:
  cuni task download 2442878 --dir ./hw
  cuni task download 2442878 --dir ./hw --start`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			exitErrf("Invalid task ID %q: %v", args[0], err)
		}

		out, err := task.New(mustClient()).Download(cmd.Context(), model.TaskDownloadInput{
			TaskID: taskID,
			Dir:    taskDownloadDir,
			Start:  taskDownloadStart,
		})
		if errors.Is(err, task.ErrNotStarted) {
			exitErrf("%v\nRe-run with --start to start the task.", err)
		}

		if err != nil {
			exitErrf("Failed to download task: %v", err)
		}

		if out.Started {
			fmt.Println("Task started.")
		}

		fmt.Printf("%s -> %s\n", out.ExerciseName, out.Dir)

		for _, f := range out.Files {
			fmt.Printf("  %s\n", f)
		}
	},
}

func init() {
	taskDownloadCmd.Flags().StringVar(&taskDownloadDir, "dir", ".", "Directory to save into")
	taskDownloadCmd.Flags().BoolVar(&taskDownloadStart, "start", false, "Start the task if it is not started yet")
	taskCmd.AddCommand(taskDownloadCmd)
}

var (
	taskSubmitURL   string
	taskSubmitFiles []string
)

var taskSubmitCmd = &cobra.Command{
	Use:   "submit <task-id>",
	Short: "Upload files and save them as the task solution",
	Long: `Upload files (and/or a link) and save them as the solution of a started task
("Сохранить решение"). The new solution replaces the previous one entirely, so pass
every file you want to keep. Until the deadline it can be replaced again.

Examples:
  cuni task submit 2442878 --file report.pdf --file solution.zip
  cuni task submit 2442878 --url https://git.example.com/me/hw5`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			exitErrf("Invalid task ID %q: %v", args[0], err)
		}

		out, err := task.New(mustClient()).Submit(cmd.Context(), model.TaskSubmitInput{
			TaskID:      taskID,
			SolutionURL: taskSubmitURL,
			Files:       taskSubmitFiles,
		})
		if err != nil {
			exitErrf("Failed to save solution: %v", err)
		}

		fmt.Printf("Saved solution for %s\n", out.ExerciseName)

		if out.SolutionURL != "" {
			fmt.Printf("  link: %s\n", out.SolutionURL)
		}

		for _, f := range out.Uploaded {
			fmt.Printf("  file: %s\n", f)
		}
	},
}

func init() {
	taskSubmitCmd.Flags().StringVar(&taskSubmitURL, "url", "", "Link to the solution (repository, document)")
	taskSubmitCmd.Flags().StringArrayVar(&taskSubmitFiles, "file", nil, "File to upload (repeatable)")
	taskCmd.AddCommand(taskSubmitCmd)
}
