package middleware

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// JWTAuthGRPC 用于gRPC接口的JWT鉴权拦截器
func JWTAuthGRPC() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// 跳过不需要鉴权的接口（如登录接口）
		if isPublicGRPCMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		// 从metadata获取令牌
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Errorf(codes.Unauthenticated, "未获取到请求元数据")
		}

		// 提取Authorization
		tokenList := md.Get("authorization")
		if len(tokenList) == 0 {
			return nil, status.Errorf(codes.Unauthenticated, "未提供Authorization令牌")
		}

		// 解析令牌
		tokenStr := strings.TrimPrefix(tokenList[0], "Bearer ")
		claims, err := ParseToken(tokenStr)
		if err != nil {
			return nil, status.Errorf(codes.Unauthenticated, "无效的令牌：%v", err)
		}

		// 将用户信息存入上下文
		newCtx := context.WithValue(ctx, "userID", claims.UserID)
		newCtx = context.WithValue(newCtx, "username", claims.Username)
		return handler(newCtx, req)
	}
}

// 判断是否为公开gRPC方法（无需鉴权）
func isPublicGRPCMethod(fullMethod string) bool {
	publicMethods := map[string]bool{
		"/teleop.TeleopService/Login": true, // 假设登录接口不需要鉴权
	}
	return publicMethods[fullMethod]
}
