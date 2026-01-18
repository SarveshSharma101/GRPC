package auth

import (
	pb "calci/proto"
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	users   map[string]*pb.User = make(map[string]*pb.User)
	Session map[string]bool     = make(map[string]bool)
)

type UserRPC struct {
	pb.UnimplementedUserServiceServer
}

func (*UserRPC) CreateUser(c context.Context, u *pb.User) (*pb.CreateRes, error) {
	_, ok := users[u.Uname]
	if ok {
		return nil, status.Error(codes.AlreadyExists, "user already exist")
	}
	users[u.Uname] = u
	return &pb.CreateRes{Uname: u.Uname}, nil
}

func (UserRPC) Login(c context.Context, l *pb.LoginReq) (*pb.LoginRes, error) {

	u, ok := users[l.Uname]
	if !ok || u.Pwd != l.Pwd {
		return nil, status.Error(codes.Unauthenticated, "login failed")
	}

	Session[u.Uname] = true
	return &pb.LoginRes{Token: "allowed"}, nil

}

func (UserRPC) Logout(c context.Context, l *pb.LogoutReq) (*pb.LogoutRes, error) {

	Session[l.Uname] = false
	return &pb.LogoutRes{Message: "logout"}, nil
}
