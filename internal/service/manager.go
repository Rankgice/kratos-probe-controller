// Package service 业务编排层
package service

import (
	"context"
	"kratos-probe-controller/internal/biz/probe_history"

	pb "kratos-probe-controller/api/manager/v1"
	"kratos-probe-controller/internal/biz/task"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type ManagerService struct {
	pb.UnimplementedManagerServiceServer

	taskUc  *task.TaskUsecase
	probeUc *probe_history.ProbeHistoryUsecase
}

func NewManagerService(taskUc *task.TaskUsecase) *ManagerService {
	return &ManagerService{taskUc: taskUc}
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
	results, err := s.probeUc.GetHistory(ctx, req.TaskId)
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
