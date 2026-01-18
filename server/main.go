package main

import (
	pb "calci/proto"
	"calci/server/auth"
	"calci/server/interceptor"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedCalciServer
}

func main() {
	list, err := net.Listen("tcp", ":5055")
	if err != nil {
		panic(err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(interceptor.Dummy, interceptor.UnaryInterceptor),
		grpc.ChainStreamInterceptor(interceptor.DummyStream, interceptor.StreamAuthInterceptor),
	)

	pb.RegisterCalciServer(grpcServer, &server{})
	pb.RegisterUserServiceServer(grpcServer, &auth.UserRPC{})

	log.Println("grpc server running on 5055")
	grpcServer.Serve(list)
}

func (*server) Add(c context.Context, r *pb.AddReq) (*pb.AddResp, error) {
	return &pb.AddResp{
		Result: r.A + r.GetB(),
	}, nil
}

func (*server) CountUp(r *pb.CountReq, s grpc.ServerStreamingServer[pb.CountResp]) error {
	for i := 1; i < int(r.GetN()); i++ {
		time.Sleep(2 * time.Second)
		if err := s.Send(
			&pb.CountResp{
				N: int32(i),
			},
		); err != nil {
			return err
		}
	}
	return nil
}

func (*server) SumStream(s grpc.ClientStreamingServer[pb.SumReq, pb.SumResp]) error {

	var sum int32
	fmt.Println("sum stream called")
	for {
		r, err := s.Recv()
		if err == io.EOF {
			fmt.Println("end")
			return s.SendAndClose(&pb.SumResp{N: sum})
		}
		if err != nil {
			fmt.Println("err")
			return err
		}
		sum += r.N
		fmt.Println("-->", sum)
	}

}

func (*server) Chat(s grpc.BidiStreamingServer[pb.ChatReq, pb.ChatResp]) error {

	for {
		r, err := s.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		m := fmt.Sprintf("number received is: %v", r.GetN())
		s.Send(&pb.ChatResp{
			M: m,
		})
	}

}
