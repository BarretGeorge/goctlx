package config

import "github.com/zeromicro/go-zero/rest"

// ApiConfig api server config
type ApiConfig struct {
	rest.RestConf
	Config Config
}

// Config core config
type Config struct{}
