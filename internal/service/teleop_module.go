package service

import (
	"EasyTeleop/internal/python/proto/gen"
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"sync"
)

// TeleopModule 遥操功能模块接口
type TeleopModule interface {
	GetTeleopGroupTypes(ctx context.Context, req *gen.EmptyRequest) (*gen.GetTeleopGroupTypesResponse, error)
	StartTeleopGroup(ctx context.Context, req *gen.TeleopGroupRequest) (*gen.EmptyResponse, error)
	StopTeleopGroup(ctx context.Context, req *gen.TeleopGroupRequest) (*gen.EmptyResponse, error)
}

// TeleopModuleImpl 遥操模块实现
type TeleopModuleImpl struct {
	mu            sync.Mutex
	runningGroups map[int32]bool
}

func NewTeleopModule() TeleopModule {
	return &TeleopModuleImpl{
		runningGroups: make(map[int32]bool),
	}
}

func (m *TeleopModuleImpl) GetTeleopGroupTypes(ctx context.Context, req *gen.EmptyRequest) (*gen.GetTeleopGroupTypesResponse, error) {
	// 实现逻辑（同之前的TeleopService）
	return &gen.GetTeleopGroupTypesResponse{
		Types: map[string]*gen.TeleopGroupType{
			"DefaultTeleopGroup": {
				Name:        "DefaultTeleopGroup",
				Description: "Default teleoperation group",
				NeedConfig: []*gen.TeleopGroupParam{
					{Name: "left_arm", Describe: "Left arm robot", Category: "robot"},
				},
			},
		},
	}, nil
}

func (m *TeleopModuleImpl) StartTeleopGroup(ctx context.Context, req *gen.TeleopGroupRequest) (*gen.EmptyResponse, error) {
	if req.Id <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "invalid group id")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.runningGroups[req.Id] {
		return nil, status.Errorf(codes.AlreadyExists, "group %d is running", req.Id)
	}
	m.runningGroups[req.Id] = true
	return &gen.EmptyResponse{}, nil
}

func (m *TeleopModuleImpl) StopTeleopGroup(ctx context.Context, req *gen.TeleopGroupRequest) (*gen.EmptyResponse, error) {
	if req.Id <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "invalid group id")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.runningGroups[req.Id] {
		return nil, status.Errorf(codes.NotFound, "group %d not running", req.Id)
	}
	delete(m.runningGroups, req.Id)
	return &gen.EmptyResponse{}, nil
}
