package aps

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

// Verify all interface is implemented
var _ ClientFuncs = (*ConnProvider)(nil)

const DefaultTimeout time.Duration = 5000

// ConnProvider ...
type ConnProvider struct {
	Mode              GRPCMode
	TCPProvider       TCPProvider
	UnixProvider      UnixProvider
	RouteResponseType utility.ResponseType
	Timeout           time.Duration
	DirectShutdown    bool
	c                 client
	_                 struct{}
}

func (cp *ConnProvider) getTimeout() (timeout time.Duration) {
	timeout = DefaultTimeout
	if cp.Timeout != 0 {
		timeout = cp.Timeout
	}
	return timeout * time.Millisecond
}

func (cp *ConnProvider) init() error {
	var err error
	var target string
	cp.c.timeout = cp.getTimeout()
	utility.RouteResponseType = cp.RouteResponseType
	ctx, cancel := context.WithTimeout(context.Background(), cp.c.timeout)
	defer cancel()
	switch cp.Mode {
	case UnixMode:
		target = fmt.Sprintf("unix://%s", cp.UnixProvider.SocketPath)
		cp.c.conn, err = grpc.DialContext(ctx, target,
			grpc.WithInsecure(),
			grpc.WithBlock(),
		)

	case TCPMode:
		fallthrough
	default:
		target = cp.TCPProvider.Host
		cp.c.conn, err = grpc.DialContext(ctx, target,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithBlock(),
		)
	}
	if err != nil {
		zap.L().Error(fmt.Sprint("APSClient Connection Error: ", err.Error(), ", with target: ", target))
	}
	return err
}

func (cp *ConnProvider) use() (c client) {
	// connection was ready
	if cp.check() {
		return cp.c
	}
	cp.Close()

	cp.c.err = cp.init()
	return cp.c
}

func (cp *ConnProvider) check() bool {
	if cp.c.conn == nil {
		return false
	}
	return cp.c.conn.GetState() == connectivity.Ready
}

// Close ...
func (cp *ConnProvider) Close() error {
	if cp.c.conn != nil {
		return cp.c.conn.Close()
	}
	return nil
}
