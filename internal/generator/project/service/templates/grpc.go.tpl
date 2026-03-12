package server

import (
	"fmt"

	"{{ .ImportRootPath }}/internal/config"
	"{{ .ImportRootPath }}/internal/svc"

	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// GrpcServer grpc server
type GrpcServer struct {
	svcCtx *svc.ServiceContext
	server *zrpc.RpcServer
	conf   config.GrpcConfig
}

// NewGrpcServer new a grpc server
func NewGrpcServer(conf config.GrpcConfig, svcCtx *svc.ServiceContext) *GrpcServer {
	return &GrpcServer{
		svcCtx: svcCtx,
		conf:   conf,
	}
}

// Start start grpc server
func (s *GrpcServer) Start() {
	s.server = zrpc.MustNewServer(s.conf.RpcServerConf, func(grpcServer *grpc.Server) {
		// TODO: register service ...
		if s.conf.Mode == service.DevMode || s.conf.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})

	fmt.Printf("start srv [%s:%s] success\n", s.conf.Name, s.conf.ListenOn)
	s.server.Start()
}

// Stop stop grpc server
func (s *GrpcServer) Stop() {
	if s.server == nil {
		return
	}

	fmt.Printf("stop srv [%s:%s] ...\n", s.conf.Name, s.conf.ListenOn)
	s.server.Stop()
	fmt.Printf("stop srv [%s:%s] success\n", s.conf.Name, s.conf.ListenOn)
}
