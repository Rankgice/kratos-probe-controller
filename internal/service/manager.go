package service

import (
	"context"

	pb "kratos-probe-controller/api/manager/v1"
	"kratos-probe-controller/internal/biz"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type ManagerService struct {
	pb.UnimplementedManagerServiceServer

	taskUc *biz.TaskUsecase
}

func NewManagerService(taskUc *biz.TaskUsecase) *ManagerService {
	return &ManagerService{taskUc: taskUc}
}

func (s *ManagerService) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskReply, error) {
	task := &biz.Task{
		Name:         req.Name,
		Url:          req.Url,
		Method:       req.Method,
		CronSpec:     req.CronSpec,
		KeywordCheck: req.KeywordCheck,
		TimeoutSec:   int(req.TimeoutSec),
	}
	id, err := s.taskUc.CreateTask(ctx, task)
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
	results, err := s.taskUc.GetProbeHistory(ctx, req.TaskId)
	if err != nil {
		return nil, err
	}

	list := make([]*pb.GetProbeHistoryReply_Record, 0, len(results))
	for _, r := range results {
		list = append(list, &pb.GetProbeHistoryReply_Record{
			Id:         0, // History ID not exposed in biz model yet, can add if needed
			StatusCode: r.StatusCode,
			LatencyMs:  r.LatencyMs,
			ErrorMsg:   r.ErrorMsg,
			CreatedAt:  &timestamppb.Timestamp{Seconds: r.CreatedAt.Unix()},
		})
	}
	return &pb.GetProbeHistoryReply{Records: list}, nil
}
