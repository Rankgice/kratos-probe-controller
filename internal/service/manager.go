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

// ==================== 任务管理 ====================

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

func (s *ManagerService) UpdateTask(ctx context.Context, req *pb.UpdateTaskRequest) (*pb.UpdateTaskReply, error) {
	t := &task.Task{
		ID:           req.Id,
		Name:         req.Name,
		Url:          req.Url,
		Method:       req.Method,
		CronSpec:     req.CronSpec,
		KeywordCheck: req.KeywordCheck,
		TimeoutSec:   int(req.TimeoutSec),
		Status:       int(req.Status),
	}
	if err := s.taskUc.UpdateTask(ctx, t); err != nil {
		return nil, err
	}
	return &pb.UpdateTaskReply{Success: true}, nil
}

func (s *ManagerService) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteTaskReply, error) {
	// 删除关联的告警规则
	if err := s.alertUc.DeleteByTaskID(ctx, req.Id); err != nil {
		s.log.Warnf("Failed to delete alert rules for task %d: %v", req.Id, err)
	}

	// 删除关联的探测历史
	if err := s.historyUc.DeleteByTaskID(ctx, req.Id); err != nil {
		s.log.Warnf("Failed to delete probe history for task %d: %v", req.Id, err)
	}

	// 删除任务
	if err := s.taskUc.DeleteTask(ctx, req.Id); err != nil {
		return nil, err
	}

	return &pb.DeleteTaskReply{Success: true}, nil
}

func (s *ManagerService) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksReply, error) {
	query := &task.TaskQuery{
		Page:     int(req.Page),
		PageSize: int(req.PageSize),
		Name:     req.Name,
		Status:   int(req.Status),
	}

	// 默认分页
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	tasks, total, err := s.taskUc.ListTasks(ctx, query)
	if err != nil {
		return nil, err
	}

	list := make([]*pb.ListTasksReply_Task, 0, len(tasks))
	for _, t := range tasks {
		list = append(list, &pb.ListTasksReply_Task{
			Id:         t.ID,
			Name:       t.Name,
			Url:        t.Url,
			Method:     t.Method,
			CronSpec:   t.CronSpec,
			TimeoutSec: int32(t.TimeoutSec),
			Status:     int32(t.Status),
			CreatedAt:  &timestamppb.Timestamp{Seconds: t.CreatedAt.Unix()},
		})
	}
	return &pb.ListTasksReply{Tasks: list, Total: total}, nil
}

// ==================== 探测历史 ====================

func (s *ManagerService) GetProbeHistory(ctx context.Context, req *pb.GetProbeHistoryRequest) (*pb.GetProbeHistoryReply, error) {
	query := &probe_history.HistoryQuery{
		TaskId:   req.TaskId,
		Status:   int(req.Status),
		Page:     int(req.Page),
		PageSize: int(req.PageSize),
	}

	// 默认分页
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	// 时间筛选
	if req.StartTime != nil {
		t := req.StartTime.AsTime()
		query.StartTime = &t
	}
	if req.EndTime != nil {
		t := req.EndTime.AsTime()
		query.EndTime = &t
	}

	results, total, err := s.historyUc.GetHistory(ctx, query)
	if err != nil {
		return nil, err
	}

	list := make([]*pb.GetProbeHistoryReply_Record, 0, len(results))
	for _, r := range results {
		list = append(list, &pb.GetProbeHistoryReply_Record{
			Id:           r.ID,
			TaskId:       r.TaskId,
			TaskName:     r.TaskName,
			StatusCode:   r.StatusCode,
			LatencyMs:    r.LatencyMs,
			ErrorMsg:     r.ErrorMsg,
			IsSuccess:    int32(r.IsSuccess),
			TraceDetails: r.TraceDetails,
			CreatedAt:    &timestamppb.Timestamp{Seconds: r.CreatedAt.Unix()},
		})
	}
	return &pb.GetProbeHistoryReply{Records: list, Total: total}, nil
}

// ==================== 告警规则 ====================

func (s *ManagerService) CreateAlertRule(ctx context.Context, req *pb.CreateAlertRuleRequest) (*pb.CreateAlertRuleReply, error) {
	rule := &alert.AlertRule{
		TaskId:        req.TaskId,
		ConditionType: req.ConditionType,
		Threshold:     req.Threshold,
		ChannelType:   req.ChannelType,
		ChannelConfig: req.ChannelConfig,
	}
	id, err := s.alertUc.CreateAlertRule(ctx, rule)
	if err != nil {
		return nil, err
	}
	return &pb.CreateAlertRuleReply{Id: id, Message: "Success"}, nil
}

func (s *ManagerService) UpdateAlertRule(ctx context.Context, req *pb.UpdateAlertRuleRequest) (*pb.UpdateAlertRuleReply, error) {
	rule := &alert.AlertRule{
		ID:            req.Id,
		ConditionType: req.ConditionType,
		Threshold:     req.Threshold,
		ChannelType:   req.ChannelType,
		ChannelConfig: req.ChannelConfig,
		IsEnabled:     int(req.IsEnabled),
	}
	if err := s.alertUc.UpdateAlertRule(ctx, rule); err != nil {
		return nil, err
	}
	return &pb.UpdateAlertRuleReply{Success: true}, nil
}

func (s *ManagerService) DeleteAlertRule(ctx context.Context, req *pb.DeleteAlertRuleRequest) (*pb.DeleteAlertRuleReply, error) {
	if err := s.alertUc.DeleteAlertRule(ctx, req.Id); err != nil {
		return nil, err
	}
	return &pb.DeleteAlertRuleReply{Success: true}, nil
}

func (s *ManagerService) ListAlertRules(ctx context.Context, req *pb.ListAlertRulesRequest) (*pb.ListAlertRulesReply, error) {
	rules, err := s.alertUc.ListAlertRules(ctx, req.TaskId)
	if err != nil {
		return nil, err
	}

	list := make([]*pb.ListAlertRulesReply_AlertRule, 0, len(rules))
	for _, r := range rules {
		list = append(list, &pb.ListAlertRulesReply_AlertRule{
			Id:            r.ID,
			TaskId:        r.TaskId,
			ConditionType: r.ConditionType,
			Threshold:     r.Threshold,
			ChannelType:   r.ChannelType,
			ChannelConfig: r.ChannelConfig,
			IsEnabled:     int32(r.IsEnabled),
		})
	}
	return &pb.ListAlertRulesReply{Rules: list}, nil
}

// ==================== 调度相关 ====================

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
	alertTriggered := s.alertUc.CheckAndAlert(ctx, t.ID, t.Name, t.Url, result)
	if alertTriggered {
		s.log.Infof("Alert triggered for task %d, disabling task", t.ID)
		t.Status = 0
		if err := s.taskUc.UpdateTask(ctx, t); err != nil {
			s.log.Errorf("Failed to disable task %d: %v", t.ID, err)
		}
	}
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
				timeoutCtx, cancelFunc := context.WithTimeout(ctx, time.Duration(t.TimeoutSec)*time.Second)
				go func(subTimeoutCtx context.Context, subCancelFunc context.CancelFunc, subTask task.Task) {
					defer subCancelFunc()
					s.ExecuteProbeAndProcess(subTimeoutCtx, &subTask)
				}(timeoutCtx, cancelFunc, *t)
			}
		}
	}
}
