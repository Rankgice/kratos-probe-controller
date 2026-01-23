package service

import (
	"context"

	pb "kratos-probe-controller/api/manager/v1"
	"kratos-probe-controller/internal/biz"
)

type ManagerService struct {
	pb.UnimplementedManagerServiceServer

	taskUc *biz.TaskUsecase
}

func NewManagerService(taskUc *biz.TaskUsecase) *ManagerService {
	return &ManagerService{taskUc: taskUc}
}

func (s *ManagerService) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskReply, error) {
	// TODO: Map proto request to business entity and call usecase
	// For now, simple stub
	return &pb.CreateTaskReply{
		Id:      1,
		Message: "Task created successfully (stub)",
	}, nil
}

func (s *ManagerService) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteTaskReply, error) {
	return &pb.DeleteTaskReply{Success: true}, nil
}

func (s *ManagerService) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksReply, error) {
	return &pb.ListTasksReply{}, nil
}

func (s *ManagerService) GetProbeHistory(ctx context.Context, req *pb.GetProbeHistoryRequest) (*pb.GetProbeHistoryReply, error) {
	return &pb.GetProbeHistoryReply{}, nil
}
