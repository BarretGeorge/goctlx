package svc

import "{{ .ImportRootPath }}/internal/config"

// ServiceContext service context
type ServiceContext struct {
	Config config.Config
}

// NewServiceContext new service context
func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
	}
}
