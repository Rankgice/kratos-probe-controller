package data

import (
	"context"
	"encoding/json"
	"time"

	pb "kratos-probe-controller/api/probe/v1"
	"kratos-probe-controller/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"google.golang.org/protobuf/types/known/durationpb"
)

type agentRepo struct {
	data *Data
	log  *log.Helper
	// Connection could be cached here or created per request (use pool/registry in production)
	// For MVP, we maintain a single client if possible or dial per request (expensive so maybe keep conn)
	client pb.ProbeServiceClient
}

func NewAgentRepo(data *Data, logger log.Logger) biz.AgentRepo {
	// TODO: Get address from config
	conn, err := grpc.DialInsecure(
		context.Background(),
		grpc.WithEndpoint("127.0.0.1:9000"),
		// grpc.WithDiscovery(r), // Use discovery in full version
	)
	if err != nil {
		// Panic or log error? If agent is down, maybe we shouldn't crash controller.
		// But repo construction usually assumes resources are available or will be.
		// Let's log error and return valid repo, but client might be nil or broken.
		// Actually grpc.Dial connects in background usually.
		log.NewHelper(logger).Errorf("Failed to dial agent: %v", err)
	}

	client := pb.NewProbeServiceClient(conn)

	return &agentRepo{
		data:   data,
		log:    log.NewHelper(logger),
		client: client,
	}
}

func (r *agentRepo) DoProbe(ctx context.Context, task *biz.Task) (*biz.ProbeResult, error) {
	req := &pb.DoProbeRequest{
		TaskId:         task.ID,
		Url:            task.Url,
		Method:         task.Method,
		Headers:        task.Headers,
		Body:           task.Body,
		KeywordToCheck: task.KeywordCheck,
		Timeout:        durationpb.New(time.Duration(task.TimeoutSec) * time.Second),
	}

	reply, err := r.client.DoProbe(ctx, req)
	if err != nil {
		return nil, err
	}

	// Map Reply to Biz Entity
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
