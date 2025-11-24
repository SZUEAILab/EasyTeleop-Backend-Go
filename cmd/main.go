package main

import (
	"EasyTeleop/internal/api/middleware"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"EasyTeleop/configs"
	"EasyTeleop/internal/api"
	"EasyTeleop/internal/device"
	"EasyTeleop/internal/python/proto/gen"
	"EasyTeleop/internal/service"
	"EasyTeleop/internal/storage"
	"google.golang.org/grpc"
)

func main() {
	// 加载配置
	if err := configs.Load(""); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	log.Println("配置加载成功")

	// 初始化数据库连接
	if err := storage.InitMySQL(); err != nil {
		log.Fatalf("Failed to initialize MySQL: %v", err)
	}
	defer storage.CloseMySQL()

	// 初始化MQTT客户端
	mqttClient, err := device.NewMQTTClient()
	if err != nil {
		log.Fatalf("Failed to create MQTT client: %v", err)
	}
	defer mqttClient.Close()

	// 启动设备状态处理
	mqttClient.StartProcessing()

	// 初始化并启动HTTP服务器
	r := api.InitRouter()
	go func() {
		httpPort := configs.AppConfig.Server.Port
		log.Printf("Starting HTTP server on :%s", httpPort)
		if err := r.Run(":" + httpPort); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	// 初始化并启动gRPC服务器
	grpcPort := ":50051" // 可根据实际需求从配置文件读取
	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen for gRPC: %v", err)
	}
	s := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.JWTAuthGRPC()),
	)

	// 注册gRPC服务（整合原service_registry.go逻辑）
	nodeID := int32(1) // 实际场景中应从配置或数据库获取节点ID
	teleopSvc := service.NewTeleopService(nodeID)
	gen.RegisterTeleopServiceServer(s, teleopSvc)

	// 启动gRPC服务
	go func() {
		log.Printf("Starting gRPC server on %s", grpcPort)
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	// 等待中断信号优雅退出
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down servers...")

	// 优雅关闭gRPC服务器
	s.GracefulStop()
	log.Println("gRPC server stopped")
}
