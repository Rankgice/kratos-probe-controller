// Package data 数据层 - Agent 远程调用
package data

import (
	"context"
	"encoding/json"
	"time"

	pb "kratos-probe-controller/api/probe/v1"
	"kratos-probe-controller/internal/biz"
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
func NewAgentRepo(agentClient *registry.AgentClient, logger log.Logger) biz.AgentClient {
	return &agentRepo{
		agentClient: agentClient,
		log:         log.NewHelper(logger),
	}
}

func (r *agentRepo) DoProbe(ctx context.Context, task *biz.Task) (*biz.ProbeResult, error) {
	// 使用 微服务.业务.方法 的方式调用
	reply, err := r.agentClient.Probe.DoProbe(ctx, &pb.DoProbeRequest{
		TaskId:         task.ID,
		Url:            task.Url,
		Method:         task.Method,
		Headers:        task.Headers,
		Body:           task.Body,
		KeywordToCheck: task.KeywordCheck,
		Timeout:        durationpb.New(time.Duration(task.TimeoutSec) * time.Second),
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

	return &biz.ProbeResult{
		TaskId:       reply.TaskId,
		StatusCode:   reply.StatusCode,
		LatencyMs:    reply.LatencyMs,
		ErrorMsg:     reply.ErrorMsg,
		TraceDetails: string(traceBytes),
		SslDays:      sslDays,
		CreatedAt:    time.Now(),
	}, nil
}
