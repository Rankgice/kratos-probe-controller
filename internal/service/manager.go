// Package service 业务编排层
package service

import (
	"context"
	"time"

	pb "kratos-probe-controller/api/manager/v1"
	"kratos-probe-controller/internal/biz/alert"
	"kratos-probe-controller/internal/biz/probe_history"
	"kratos-probe-controller/internal/biz/task"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ManagerService struct {
	pb.UnimplementedManagerServiceServer

	taskUc    *task.TaskUsecase
	historyUc *probe_history.ProbeHistoryUsecase
	alertUc   *alert.AlertUsecase
	log       *log.Helper
}

func NewManagerService(
	taskUc *task.TaskUsecase,
	historyUc *probe_history.ProbeHistoryUsecase,
	alertUc *alert.AlertUsecase,
	logger log.Logger,
) *ManagerService {
	return &ManagerService{
		taskUc:    taskUc,
		historyUc: historyUc,
		alertUc:   alertUc,
		log:       log.NewHelper(logger),
	}
}

func (s *ManagerService) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskReply, error) {
	t := &task.Task{
		Name:         req.Name,
		Url:          req.Url,
		Method:       req.Method,
		CronSpec:     req.CronSpec,
		KeywordCheck: req.KeywordCheck,
		TimeoutSec:   int(req.TimeoutSec),
	}
	id, err := s.taskUc.CreateTask(ctx, t)
	if err != nil {
		return nil, err
	}
	return &pb.CreateTaskReply{
		Id:      id,
		Message: "Success",
	}, nil
}

func (s *ManagerService) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteTaskReply, error) {
	err := s.taskUc.DeleteTask(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.DeleteTaskReply{Success: true}, nil
}

func (s *ManagerService) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksReply, error) {
	tasks, err := s.taskUc.ListTasks(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]*pb.ListTasksReply_Task, 0, len(tasks))
	for _, t := range tasks {
		list = append(list, &pb.ListTasksReply_Task{
			Id:       t.ID,
			Name:     t.Name,
			Url:      t.Url,
			CronSpec: t.CronSpec,
			Status:   int32(t.Status),
		})
	}
	return &pb.ListTasksReply{Tasks: list}, nil
}

func (s *ManagerService) GetProbeHistory(ctx context.Context, req *pb.GetProbeHistoryRequest) (*pb.GetProbeHistoryReply, error) {
	results, err := s.historyUc.GetHistory(ctx, req.TaskId)
	if err != nil {
		return nil, err
	}

	list := make([]*pb.GetProbeHistoryReply_Record, 0, len(results))
	for _, r := range results {
		list = append(list, &pb.GetProbeHistoryReply_Record{
			Id:         0,
			StatusCode: r.StatusCode,
			LatencyMs:  r.LatencyMs,
			ErrorMsg:   r.ErrorMsg,
			CreatedAt:  &timestamppb.Timestamp{Seconds: r.CreatedAt.Unix()},
		})
	}
	return &pb.GetProbeHistoryReply{Records: list}, nil
}

// ExecuteProbeAndProcess 执行探测并处理结果（编排多个 UseCase）
func (s *ManagerService) ExecuteProbeAndProcess(ctx context.Context, t *task.Task) {
	result, err := s.taskUc.ExecuteProbe(ctx, t)
	if err != nil {
		s.log.Errorf("Probe failed: %v", err)
		result = &probe_history.ProbeResult{
			TaskId:     t.ID,
			StatusCode: 0,
			LatencyMs:  0,
			ErrorMsg:   err.Error(),
			CreatedAt:  time.Now(),
		}
	}

	// 保存结果
	if err := s.historyUc.SaveResult(ctx, result); err != nil {
		s.log.Errorf("Failed to save probe result: %v", err)
	}

	// 检查告警
	s.alertUc.CheckAndAlert(ctx, t.ID, t.Name, result)
}

// StartScheduler 启动调度器（Service 层编排）
func (s *ManagerService) StartScheduler(ctx context.Context) {
	s.log.Info("Starting scheduler...")
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info("Scheduler stopped")
			return
		case <-ticker.C:
			tasks, err := s.taskUc.ListActiveTasks(ctx)
			if err != nil {
				s.log.Errorf("Failed to list tasks: %v", err)
				continue
			}
			for _, t := range tasks {
				go s.ExecuteProbeAndProcess(ctx, t)
			}
		}
	}
}
