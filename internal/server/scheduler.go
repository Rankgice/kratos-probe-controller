package server

import (
	"context"
	"kratos-probe-controller/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

// SchedulerServer is a background worker that runs the scheduler.
// It implements the transport.Server interface (Start/Stop).
type SchedulerServer struct {
	taskUc *biz.TaskUsecase
	log    *log.Helper
	ctx    context.Context
	cancel context.CancelFunc
}

func NewSchedulerServer(taskUc *biz.TaskUsecase, logger log.Logger) *SchedulerServer {
	ctx, cancel := context.WithCancel(context.Background())
	return &SchedulerServer{
		taskUc: taskUc,
		log:    log.NewHelper(logger),
		ctx:    ctx,
		cancel: cancel,
	}
}

func (s *SchedulerServer) Start(ctx context.Context) error {
	s.log.Info("Scheduler Server starting...")
	// Run the scheduler in a goroutine
	go s.taskUc.StartScheduler(s.ctx)
	return nil
}

func (s *SchedulerServer) Stop(ctx context.Context) error {
	s.log.Info("Scheduler Server stopping...")
	s.cancel()
	return nil
}
