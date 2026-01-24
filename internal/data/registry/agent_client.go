// Package registry 远程服务客户端连接
package registry

import (
	"context"
	"time"

	pb "kratos-probe-controller/api/probe/v1"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// AgentClient Agent 微服务客户端
type AgentClient struct {
	Probe pb.ProbeServiceClient
	// 将来可扩展其他业务 client
	// Metrics pb.MetricsServiceClient
}

// NewAgentClient 创建 Agent 微服务客户端
func NewAgentClient(logger log.Logger, r registry.Discovery) *AgentClient {
	conn, err := grpc.DialInsecure(
		context.Background(),
		grpc.WithEndpoint("discovery:///kratos-probe-agent.grpc"),
		grpc.WithDiscovery(r),
		grpc.WithTimeout(time.Second*30),
	)
	if err != nil {
		log.NewHelper(logger).Errorf("Failed to dial agent: %v", err)
		return nil
	}

	return &AgentClient{
		Probe: pb.NewProbeServiceClient(conn),
	}
}
