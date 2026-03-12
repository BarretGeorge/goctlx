package router

import (
	"{{ .ImportRootPath }}/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

// RegisterHandlers register http handlers to routes
func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	_ = server
	_ = serverCtx
	// TODO: register api handlers ...
}
