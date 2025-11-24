package handler

import (
	"EasyTeleop/internal/python/proto/gen"
	"context"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"io"
)

// ForwardHandler 转发请求到Python服务的处理器
type ForwardHandler struct {
	grpcClient gen.TeleopServiceClient
}

// NewForwardHandler 创建转发处理器实例
func NewForwardHandler() *ForwardHandler {
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic("初始化gRPC客户端失败: " + err.Error())
	}
	return &ForwardHandler{
		grpcClient: gen.NewTeleopServiceClient(conn),
	}
}

// ForwardToPython 实现转发逻辑
func (h *ForwardHandler) ForwardToPython(c *gin.Context) {
	// 读取请求体
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(500, gin.H{"error": "读取请求体失败: " + err.Error()})
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(c.Request.Body)

	// 构建gRPC请求
	req := &gen.ApiForwardRequest{
		ApiPath: c.Param("path"),
		Method:  c.Request.Method,
		Body:    body,
		Headers: make(map[string]string),
	}
	for k, v := range c.Request.Header {
		if len(v) > 0 {
			req.Headers[k] = v[0]
		}
	}

	// 调用gRPC服务
	stream, err := h.grpcClient.ForwardApiStream(context.Background(), req)
	if err != nil {
		c.JSON(500, gin.H{"error": "调用gRPC服务失败: " + err.Error()})
		return
	}

	// 处理流响应
	var finalResp *gen.ApiForwardResponse
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			c.JSON(500, gin.H{"error": "接收响应失败: " + err.Error()})
			return
		}
		if resp.IsFinal {
			finalResp = resp
		}
	}

	// 返回结果
	if finalResp != nil {
		c.JSON(int(finalResp.Code), gin.H{
			"code":    finalResp.Code,
			"message": finalResp.Message,
			"data":    finalResp.Data,
		})
	} else {
		c.JSON(200, gin.H{"message": "转发完成"})
	}
}
