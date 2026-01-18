package interceptor

import (
	"calci/server/auth"
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var (
	skipMethods = map[string]string{
		"/user.UserService/CreateUser": "",
		"/user.UserService/login":      "",
	}
)

func Auth(ctx context.Context) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.FailedPrecondition, "metadata not present")
	}
	uname := md.Get("uname")
	if len(uname) == 0 {
		return status.Error(codes.Unauthenticated, "missing authorization")
	}

	s, ok := auth.Session[uname[0]]
	if !ok || !s {
		return status.Error(codes.FailedPrecondition, "user not loged in")
	}
	return nil
}

func UnaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
	_, ok := skipMethods[info.FullMethod]
	if !ok {
		if err := Auth(ctx); err != nil {
			return nil, err
		}
	}

	return handler(ctx, req)

}

func StreamAuthInterceptor(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {

	ctx := ss.Context()

	if err := Auth(ctx); err != nil {
		return err
	}

	return handler(srv, ss)
}

func Dummy(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
	start := time.Now()

	resp, err = handler(ctx, req)

	duration := time.Since(start)

	log.Printf(
		"[UNARY] method=%s duration=%s error=%v",
		info.FullMethod,
		duration,
		err,
	)

	return resp, err

}

func DummyStream(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {

	start := time.Now()

	err := handler(srv, ss)

	duration := time.Since(start)

	log.Printf(
		"[STREAM] method=%s duration=%s error=%v clientStream=%v serverStream=%v",
		info.FullMethod,
		duration,
		err,
		info.IsClientStream,
		info.IsServerStream,
	)

	return err
}
