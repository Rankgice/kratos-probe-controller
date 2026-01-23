// Package data 数据层 - Agent 远程调用
package data

import (
	"context"
	"encoding/json"
	"time"

	pb "kratos-probe-controller/api/probe/v1"
	"kratos-probe-controller/internal/biz/probe_history"
	"kratos-probe-controller/internal/biz/task"
	"kratos-probe-controller/internal/data/registry"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/durationpb"
)

// ==================== Repository ====================

type agentRepo struct {
	agentClient *registry.AgentClient
	log         *log.Helper
}

// NewAgentRepo 创建 Agent 仓储
func NewAgentRepo(agentClient *registry.AgentClient, logger log.Logger) task.AgentClient {
	return &agentRepo{
		agentClient: agentClient,
		log:         log.NewHelper(logger),
	}
}

func (r *agentRepo) DoProbe(ctx context.Context, t *task.Task) (*probe_history.ProbeResult, error) {
	// 使用 微服务.业务.方法 的方式调用
	reply, err := r.agentClient.Probe.DoProbe(ctx, &pb.DoProbeRequest{
		TaskId:         t.ID,
		Url:            t.Url,
		Method:         t.Method,
		Headers:        t.Headers,
		Body:           t.Body,
		KeywordToCheck: t.KeywordCheck,
		Timeout:        durationpb.New(time.Duration(t.TimeoutSec) * time.Second),
	})
	if err != nil {
		r.log.Errorf("Agent DoProbe error: %v", err)
		return nil, err
	}

	// 转换为领域实体
	traceBytes, _ := json.Marshal(reply.Trace)

	sslDays := int32(-1)
	if reply.Trace != nil {
		sslDays = reply.Trace.SslDaysRemaining
	}

	return &probe_history.ProbeResult{
		TaskId:       reply.TaskId,
		StatusCode:   reply.StatusCode,
		LatencyMs:    reply.LatencyMs,
		ErrorMsg:     reply.ErrorMsg,
		TraceDetails: string(traceBytes),
		SslDays:      sslDays,
		CreatedAt:    time.Now(),
	}, nil
}
