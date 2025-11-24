package service

import (
	"EasyTeleop/internal/python/proto/gen"
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// DeviceModule 设备功能模块接口
type DeviceModule interface {
	GetDeviceTypes(ctx context.Context, req *gen.EmptyRequest) (*gen.GetDeviceTypesResponse, error)
	TestDevice(ctx context.Context, req *gen.TestDeviceRequest) (*gen.TestDeviceResponse, error)
}

// DeviceModuleImpl 设备模块实现
type DeviceModuleImpl struct {
	// 设备相关状态管理
}

func NewDeviceModule() DeviceModule {
	return &DeviceModuleImpl{}
}

func (m *DeviceModuleImpl) GetDeviceTypes(ctx context.Context, req *gen.EmptyRequest) (*gen.GetDeviceTypesResponse, error) {
	// 实现逻辑（同之前的DeviceService）
	return &gen.GetDeviceTypesResponse{
		Categories: map[string]*gen.DeviceCategory{
			"camera": {
				Types: map[string]*gen.DeviceTypeConfig{
					"realsense": {
						Name:        "RealSenseCamera",
						Description: "Intel RealSense Depth Camera",
						NeedConfig: map[string]*gen.ConfigParam{
							"ip": {
								Type:        "string",
								Description: "Camera IP address",
								StrDefault:  "192.168.1.100",
							},
						},
					},
				},
			},
		},
	}, nil
}

func (m *DeviceModuleImpl) TestDevice(ctx context.Context, req *gen.TestDeviceRequest) (*gen.TestDeviceResponse, error) {
	// 实现逻辑（同之前的DeviceService）
	if req.Category == "" || req.Type == "" {
		return nil, status.Errorf(codes.InvalidArgument, "category and type are required")
	}
	return &gen.TestDeviceResponse{Result: 1}, nil
}
