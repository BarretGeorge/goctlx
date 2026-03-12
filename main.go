package main

import (
	"os"

	"goctlx/internal/command"
)

func main() {
	os.Exit(command.Run(os.Args[1:], os.Stdout, os.Stderr))
}

// ./goctlx model mysql datasource -url="root:123456@tcp(127.0.0.1:3306)/services_user" -dir="./gen/model" -cache=true --style=go_zero

// ./goctlx service -dir="./gen/service" -pb="/workspace/goctlx/protoc/demo.proto" --style=go_zero

// ./goctlx api -dir="./gen/api" -pb="/workspace/goctlx/protoc/demo.proto" --style=go_zero

// ./goctlx gateway -dir="./gen/gateway" -pb="/workspace/goctlx/protoc/demo.proto" --style=go_zero

// ./goctlx new api

// ./goctlx new service

// ./goctlx new gateway
