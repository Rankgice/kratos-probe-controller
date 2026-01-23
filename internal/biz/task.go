package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type Task struct {
	ID           int64
	Name         string
	Url          string
	Method       string
	Headers      map[string]string
	Body         string
	KeywordCheck string
	CronSpec     string
	TimeoutSec   int
	Status       int // 1: Enabled, 0: Disabled
}

type ProbeResult struct {
	TaskId       int64
	StatusCode   int32
	LatencyMs    int64
	ErrorMsg     string
	TraceDetails string // JSON string
	SslDays      int32
	CreatedAt    time.Time
}

type TaskRepo interface {
	CreateTask(ctx context.Context, task *Task) (int64, error)
	DeleteTask(ctx context.Context, id int64) error
	ListActiveTasks(ctx context.Context) ([]*Task, error)
	ListAllTasks(ctx context.Context) ([]*Task, error)
	SaveProbeResult(ctx context.Context, result *ProbeResult) error
	GetProbeHistory(ctx context.Context, taskId int64) ([]*ProbeResult, error)
}

type AgentRepo interface {
	DoProbe(ctx context.Context, task *Task) (*ProbeResult, error)
}

type TaskUsecase struct {
	repo      TaskRepo
	agentRepo AgentRepo
	alertUc   *AlertUsecase
	log       *log.Helper
}

func NewTaskUsecase(repo TaskRepo, agentRepo AgentRepo, alertUc *AlertUsecase, logger log.Logger) *TaskUsecase {
	return &TaskUsecase{repo: repo, agentRepo: agentRepo, alertUc: alertUc, log: log.NewHelper(logger)}
}

func (uc *TaskUsecase) ExecuteProbe(ctx context.Context, task *Task) {
	uc.log.Infof("Executing probe for task: %s (%s)", task.Name, task.Url)

	result, err := uc.agentRepo.DoProbe(ctx, task)
	if err != nil {
		uc.log.Errorf("Probe failed: %v", err)
		result = &ProbeResult{
			TaskId:     task.ID,
			StatusCode: 0,
			LatencyMs:  0,
			ErrorMsg:   err.Error(),
			CreatedAt:  time.Now(),
		}
	}

	uc.repo.SaveProbeResult(ctx, result)
	uc.alertUc.CheckAndAlert(ctx, task, result)
}

func (uc *TaskUsecase) CreateTask(ctx context.Context, task *Task) (int64, error) {
	return uc.repo.CreateTask(ctx, task)
}

func (uc *TaskUsecase) DeleteTask(ctx context.Context, id int64) error {
	return uc.repo.DeleteTask(ctx, id)
}

func (uc *TaskUsecase) ListTasks(ctx context.Context) ([]*Task, error) {
	return uc.repo.ListAllTasks(ctx)
}

func (uc *TaskUsecase) GetProbeHistory(ctx context.Context, taskId int64) ([]*ProbeResult, error) {
	return uc.repo.GetProbeHistory(ctx, taskId)
}

func (uc *TaskUsecase) StartScheduler(ctx context.Context) {
	uc.log.Info("Starting scheduler...")
	ticker := time.NewTicker(10 * time.Second) // Check every 10s
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			uc.log.Info("Scheduler stopped")
			return
		case <-ticker.C:
			tasks, err := uc.repo.ListActiveTasks(ctx)
			if err != nil {
				uc.log.Errorf("Failed to list tasks: %v", err)
				continue
			}
			for _, task := range tasks {
				// In a real system, we would check cron spec here
				// For now, we just execute it
				go uc.ExecuteProbe(ctx, task)
			}
		}
	}
}
