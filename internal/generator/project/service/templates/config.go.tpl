package config

import (
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
)

// GrpcConfig grpc config
type GrpcConfig struct {
	zrpc.RpcServerConf
	Config
}

// MqConfig mq config
type MqConfig struct {
	service.ServiceConf
	Config
}

// JobConfig job config
type JobConfig struct {
	service.ServiceConf
	Config
}

// Config core config
type Config struct{}
