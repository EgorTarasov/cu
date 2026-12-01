package mcp

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/EgorTarasov/cu/internal/telemetry"

	"github.com/EgorTarasov/cu/internal/mcp/tool/coursestructure"
	"github.com/EgorTarasov/cu/internal/mcp/tool/coursesummary"
	"github.com/EgorTarasov/cu/internal/mcp/tool/downloadmaterials"
	"github.com/EgorTarasov/cu/internal/mcp/tool/listtimechannels"
	"github.com/EgorTarasov/cu/internal/mcp/tool/longreadsummary"
	"github.com/EgorTarasov/cu/internal/mcp/tool/readmaterial"
	"github.com/EgorTarasov/cu/internal/mcp/tool/readtimechannel"
	"github.com/EgorTarasov/cu/internal/mcp/tool/readtimethread"
	searchCourses "github.com/EgorTarasov/cu/internal/mcp/tool/searchcourses"
	"github.com/EgorTarasov/cu/internal/mcp/tool/searchtimeposts"
	"github.com/EgorTarasov/cu/internal/mcp/tool/studentprofile"
	"github.com/EgorTarasov/cu/internal/mcp/tool/themesummary"
	"github.com/EgorTarasov/cu/internal/mcp/tool/timeunread"
	"github.com/EgorTarasov/cu/internal/model"
	"github.com/EgorTarasov/cu/internal/usecase/timechat"
	"github.com/EgorTarasov/cu/internal/version"

	"github.com/EgorTarasov/cu/internal/gateway/cu"
	"github.com/EgorTarasov/cu/internal/mcp/tool/deadlines"
	"github.com/EgorTarasov/cu/internal/mcp/tool/downloadtask"
	"github.com/EgorTarasov/cu/internal/mcp/tool/grades"
	"github.com/EgorTarasov/cu/internal/mcp/tool/listcourses"
	"github.com/EgorTarasov/cu/internal/mcp/tool/materials"
	"github.com/EgorTarasov/cu/internal/mcp/tool/submittask"
	"github.com/EgorTarasov/cu/internal/mcp/tool/task"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type LMSClient interface {
	GetCurrentStudent(ctx context.Context) (*cu.Student, error)
	GetStudentCourses(ctx context.Context, limit int, state string) (*cu.StudentCoursesResponse, error)
	GetAllCourses(ctx context.Context) (active, archived []cu.StudentCourse, err error)
	ResolveCourse(ctx context.Context, query string) (int, string, error)
	GetCourse(ctx context.Context, courseID int) (*cu.Course, error)
	GetCourseOverview(ctx context.Context, courseID int) (*cu.CourseOverview, error)
	GetTheme(ctx context.Context, themeID int) (*cu.Theme, error)
	GetDeadlines(ctx context.Context, limit int, courseID *int) ([]cu.Deadline, error)
	GetCourseProgress(ctx context.Context, courseID int) (*cu.CourseProgress, error)
	GetStudentPerformance(ctx context.Context, courseID int) (*cu.StudentPerformance, error)
	GetActivitiesPerformance(ctx context.Context, courseID int) (*cu.ActivitiesPerformance, error)
	GetCourseExercises(ctx context.Context, courseID int) (*cu.CourseExercises, error)
	GetTask(ctx context.Context, taskID int) (*cu.Task, error)
	StartTask(ctx context.Context, taskID int) error
	UploadSolutionFile(ctx context.Context, taskID int, path string) (*cu.SolutionContent, error)
	SubmitSolution(ctx context.Context, taskID int, in cu.SolutionInput) error
	DownloadAttachment(ctx context.Context, att cu.Attachment, destDir string) (string, error)
	GetLongread(ctx context.Context, longreadID int) (*cu.Longread, error)
	GetLongReadContent(ctx context.Context, longReadID int) (*cu.MaterialsResponse, error)
	DownloadFile(ctx context.Context, material cu.Material, destDir string) (string, error)
}

// TimeChat reads time.cu.ru; it has no sending or read-marking methods by design.
type TimeChat interface {
	ListChannels(ctx context.Context, f timechat.ChannelsFilter) ([]model.TimeChannel, error)
	ChannelPosts(ctx context.Context, query string, since *time.Time, limit int) (*model.TimeChannelPosts, error)
	Thread(ctx context.Context, postID string) (*model.TimeChannelPosts, error)
	Search(ctx context.Context, terms string, limit int) (*model.TimeSearchOutput, error)
	Updates(ctx context.Context, in model.TimeUpdatesInput) (*model.TimeUpdatesOutput, error)
}

type GitLabClient interface {
	GetRawFile(ctx context.Context, project, ref, filePath string) ([]byte, error)
	DownloadGitLabLink(ctx context.Context, link, destDir string) ([]string, error)
}

type Server struct {
	lms    LMSClient
	gitlab GitLabClient
	chat   TimeChat
	srv    *mcp.Server

	// telemetry state for the current stdio session
	sessionID      string
	clientName     atomic.Value // string, set on initialize
	toolCalls      atomic.Int64
	lastToolCallMS atomic.Int64
}

func NewServer(lms LMSClient, gitlab GitLabClient, chat TimeChat) *Server {
	s := &Server{
		lms:       lms,
		gitlab:    gitlab,
		chat:      chat,
		sessionID: telemetry.NewSessionID(),
	}

	s.srv = mcp.NewServer(&mcp.Implementation{
		Name:    "cu-university",
		Version: version.Version,
	}, nil)

	s.srv.AddReceivingMiddleware(s.telemetryMiddleware())
	s.registerTools()

	return s
}

func (s *Server) Run(ctx context.Context) error {
	start := time.Now()
	err := s.srv.Run(ctx, &mcp.StdioTransport{})

	t := telemetry.Default()
	t.MCPSessionEnded(s.sessionID, time.Since(start), int(s.toolCalls.Load()))
	t.Flush(telemetry.DefaultFlushTimeout)

	return err
}

func (s *Server) registerTools() {
	mcp.AddTool(s.srv, studentprofile.Definition, studentprofile.NewHandler(s.lms))
	mcp.AddTool(s.srv, listcourses.Definition, listcourses.NewHandler(s.lms))
	mcp.AddTool(s.srv, searchCourses.Definition, searchCourses.NewHandler(s.lms))
	mcp.AddTool(s.srv, coursesummary.Definition, coursesummary.NewHandler(s.lms))
	mcp.AddTool(s.srv, coursestructure.Definition, coursestructure.NewHandler(s.lms))
	mcp.AddTool(s.srv, themesummary.Definition, themesummary.NewHandler(s.lms))
	mcp.AddTool(s.srv, longreadsummary.Definition, longreadsummary.NewHandler(s.lms))
	mcp.AddTool(s.srv, deadlines.Definition, deadlines.NewHandler(s.lms))
	mcp.AddTool(s.srv, task.Definition, task.NewHandler(s.lms))
	mcp.AddTool(s.srv, downloadtask.Definition, downloadtask.NewHandler(s.lms))
	mcp.AddTool(s.srv, submittask.Definition, submittask.NewHandler(s.lms))
	mcp.AddTool(s.srv, grades.Definition, grades.NewHandler(s.lms))
	mcp.AddTool(s.srv, materials.Definition, materials.NewHandler(s.lms))
	mcp.AddTool(s.srv, readmaterial.Definition, readmaterial.NewHandler(s.lms, s.gitlab))
	mcp.AddTool(s.srv, downloadmaterials.Definition, downloadmaterials.NewHandler(s.lms, s.gitlab))
	mcp.AddTool(s.srv, listtimechannels.Definition, listtimechannels.NewHandler(s.chat))
	mcp.AddTool(s.srv, timeunread.Definition, timeunread.NewHandler(s.chat))
	mcp.AddTool(s.srv, readtimechannel.Definition, readtimechannel.NewHandler(s.chat))
	mcp.AddTool(s.srv, readtimethread.Definition, readtimethread.NewHandler(s.chat))
	mcp.AddTool(s.srv, searchtimeposts.Definition, searchtimeposts.NewHandler(s.chat))
}
