package server

import (
	"context"

	"kratos-probe-controller/internal/service"

	"github.com/go-kratos/kratos/v2/log"
)

// SchedulerServer is a background worker that runs the scheduler.
// It implements the transport.Server interface (Start/Stop).
type SchedulerServer struct {
	managerSvc *service.ManagerService
	log        *log.Helper
	ctx        context.Context
	cancel     context.CancelFunc
}

func NewSchedulerServer(managerSvc *service.ManagerService, logger log.Logger) *SchedulerServer {
	ctx, cancel := context.WithCancel(context.Background())
	return &SchedulerServer{
		managerSvc: managerSvc,
		log:        log.NewHelper(logger),
		ctx:        ctx,
		cancel:     cancel,
	}
}

func (s *SchedulerServer) Start(ctx context.Context) error {
	s.log.Info("Scheduler Server starting...")
	go s.managerSvc.StartScheduler(s.ctx)
	return nil
}

func (s *SchedulerServer) Stop(ctx context.Context) error {
	s.log.Info("Scheduler Server stopping...")
	s.cancel()
	return nil
}
