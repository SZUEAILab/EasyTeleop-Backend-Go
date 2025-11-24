package service

import (
	"EasyTeleop/internal/python/proto/gen"
	"context"
)

// NodeModule 节点功能模块接口
type NodeModule interface {
	GetNodeID(ctx context.Context, req *gen.GetNodeIDRequest) (*gen.GetNodeIDResponse, error)
	UpdateConfig(ctx context.Context, req *gen.EmptyRequest) (*gen.EmptyResponse, error)
}

// NodeModuleImpl 节点模块实现
type NodeModuleImpl struct {
	nodeID int32
}

func NewNodeModule(nodeID int32) NodeModule {
	return &NodeModuleImpl{nodeID: nodeID}
}

func (m *NodeModuleImpl) GetNodeID(ctx context.Context, req *gen.GetNodeIDRequest) (*gen.GetNodeIDResponse, error) {
	return &gen.GetNodeIDResponse{Id: m.nodeID}, nil
}

func (m *NodeModuleImpl) UpdateConfig(ctx context.Context, req *gen.EmptyRequest) (*gen.EmptyResponse, error) {
	// 配置刷新逻辑
	return &gen.EmptyResponse{}, nil
}
