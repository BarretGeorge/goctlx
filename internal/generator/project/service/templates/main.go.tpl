package main

import (
	"flag"
	"fmt"

	"{{ .ImportRootPath }}/internal/config"
	"{{ .ImportRootPath }}/internal/server"
	"{{ .ImportRootPath }}/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/proc"
)

var confFile = flag.String("f", "etc/conf.yaml", "the service config file")

func main() {
	flag.Parse()

	var c config.GrpcConfig
	conf.MustLoad(*confFile, &c, conf.UseEnv())
	svcCtx := svc.NewServiceContext(c.Config)

	grpcServer := server.NewGrpcServer(c, svcCtx)

	proc.AddShutdownListener(func() {
		grpcServer.Stop()
		fmt.Println("service signal graceful shutdown")
	})

	grpcServer.Start()
}
