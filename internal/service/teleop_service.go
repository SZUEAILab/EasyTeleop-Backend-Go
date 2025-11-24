package service

import (
	"EasyTeleop/internal/python/proto/gen"
	"context"
	"fmt"
	"google.golang.org/grpc"
)

// TeleopService 统一的gRPC服务实现
type TeleopService struct {
	gen.UnimplementedTeleopServiceServer // 嵌入未实现的方法，保证兼容性
	deviceModule                         DeviceModule
	nodeModule                           NodeModule
	teleopModule                         TeleopModule
}

// NewTeleopService 创建服务实例
func NewTeleopService(nodeID int32) *TeleopService {
	return &TeleopService{
		deviceModule: NewDeviceModule(),
		nodeModule:   NewNodeModule(nodeID),
		teleopModule: NewTeleopModule(),
	}
}

// 显式实现所有接口方法，转发到对应模块

func (s *TeleopService) GetNodeID(ctx context.Context, req *gen.GetNodeIDRequest) (*gen.GetNodeIDResponse, error) {
	return s.nodeModule.GetNodeID(ctx, req)
}

func (s *TeleopService) GetDeviceTypes(ctx context.Context, req *gen.EmptyRequest) (*gen.GetDeviceTypesResponse, error) {
	return s.deviceModule.GetDeviceTypes(ctx, req)
}

func (s *TeleopService) GetTeleopGroupTypes(ctx context.Context, req *gen.EmptyRequest) (*gen.GetTeleopGroupTypesResponse, error) {
	return s.teleopModule.GetTeleopGroupTypes(ctx, req)
}

func (s *TeleopService) TestDevice(ctx context.Context, req *gen.TestDeviceRequest) (*gen.TestDeviceResponse, error) {
	return s.deviceModule.TestDevice(ctx, req)
}

func (s *TeleopService) UpdateConfig(ctx context.Context, req *gen.EmptyRequest) (*gen.EmptyResponse, error) {
	return s.nodeModule.UpdateConfig(ctx, req)
}

func (s *TeleopService) StartTeleopGroup(ctx context.Context, req *gen.TeleopGroupRequest) (*gen.EmptyResponse, error) {
	return s.teleopModule.StartTeleopGroup(ctx, req)
}

func (s *TeleopService) StopTeleopGroup(ctx context.Context, req *gen.TeleopGroupRequest) (*gen.EmptyResponse, error) {
	return s.teleopModule.StopTeleopGroup(ctx, req)
}

// 修正后的服务端流式接口实现
func (s *TeleopService) ForwardApiStream(
	req *gen.ApiForwardRequest,
	stream grpc.ServerStreamingServer[gen.ApiForwardResponse], // 标准流式参数类型
) error {
	// 从流式参数中获取上下文（替代直接传入的 context.Context）
	ctx := stream.Context()

	// 1. 检查上下文是否已取消（客户端断开连接时退出）
	if ctx.Err() != nil {
		return ctx.Err()
	}

	// 2. 发送初始响应
	if err := stream.Send(&gen.ApiForwardResponse{
		Code:    0,
		Message: "开始转发 API 请求: " + req.Method + " " + req.ApiPath,
		IsFinal: false,
	}); err != nil {
		return fmt.Errorf("发送初始响应失败: %w", err)
	}

	// 3. 分块处理请求体（示例逻辑）
	chunkSize := 1024
	for i := 0; i < len(req.Body); i += chunkSize {
		if ctx.Err() != nil { // 检查上下文状态
			return ctx.Err()
		}

		end := i + chunkSize
		if end > len(req.Body) {
			end = len(req.Body)
		}
		isFinal := end == len(req.Body)

		if err := stream.Send(&gen.ApiForwardResponse{
			Message: fmt.Sprintf("已转发 %d/%d 字节", end, len(req.Body)),
			IsFinal: isFinal,
		}); err != nil {
			return fmt.Errorf("发送数据块失败: %w", err)
		}
	}

	// 4. 发送最终响应
	return stream.Send(&gen.ApiForwardResponse{
		Code:    0,
		Message: "API 请求转发完成",
		IsFinal: true,
	})
}
