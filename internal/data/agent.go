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
	// 调用 Agent 微服务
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

	// 构建 TraceDetails JSON
	traceDetails := buildTraceDetails(reply)

	// 提取状态码和 SSL 天数
	statusCode := int32(0)
	sslDays := int32(-1)
	isSuccess := 0

	if reply.Success {
		isSuccess = 1
	}

	if reply.HttpExtra != nil {
		statusCode = reply.HttpExtra.StatusCode
		sslDays = reply.HttpExtra.SslDaysRemaining
	} else if reply.TcpExtra != nil {
		if reply.Success {
			statusCode = 200
		}
	} else if reply.PingExtra != nil {
		if reply.Success {
			statusCode = 200
		}
	}

	return &probe_history.ProbeResult{
		TaskId:       reply.TaskId,
		StatusCode:   statusCode,
		LatencyMs:    reply.LatencyMs,
		ErrorMsg:     reply.ErrorMsg,
		IsSuccess:    isSuccess,
		TraceDetails: traceDetails,
		SslDays:      sslDays,
		CreatedAt:    time.Now(),
	}, nil
}

// buildTraceDetails 构建 TraceDetails JSON
func buildTraceDetails(reply *pb.DoProbeReply) string {
	details := map[string]interface{}{
		"probe_type": reply.ProbeType,
		"success":    reply.Success,
		"error_type": reply.ErrorType,
		"latency_ms": reply.LatencyMs,
		"agent_id":   reply.AgentId,
	}

	if reply.HttpExtra != nil {
		details["http"] = map[string]interface{}{
			"status_code":        reply.HttpExtra.StatusCode,
			"response_size":      reply.HttpExtra.ResponseSize,
			"dns_lookup_ms":      reply.HttpExtra.DnsLookupMs,
			"tcp_connection_ms":  reply.HttpExtra.TcpConnectionMs,
			"tls_handshake_ms":   reply.HttpExtra.TlsHandshakeMs,
			"ttfb_ms":            reply.HttpExtra.TtfbMs,
			"ssl_days_remaining": reply.HttpExtra.SslDaysRemaining,
			"keyword_matched":    reply.HttpExtra.KeywordMatched,
		}
	}

	if reply.TcpExtra != nil {
		details["tcp"] = map[string]interface{}{
			"remote_ip": reply.TcpExtra.RemoteIp,
		}
	}

	if reply.PingExtra != nil {
		details["ping"] = map[string]interface{}{
			"sent":        reply.PingExtra.Sent,
			"received":    reply.PingExtra.Received,
			"packet_loss": reply.PingExtra.PacketLoss,
			"rtt_avg_ms":  reply.PingExtra.RttAvgMs,
			"rtt_min_ms":  reply.PingExtra.RttMinMs,
			"rtt_max_ms":  reply.PingExtra.RttMaxMs,
		}
	}

	jsonBytes, _ := json.Marshal(details)
	return string(jsonBytes)
}
