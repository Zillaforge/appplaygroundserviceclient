package aps

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func syncProjects(c client, ctxs ...context.Context) (err error) {
	if c.err != nil {
		return c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	_, err = pb.NewProjectCRUDControllerClient(c.conn).SyncProjects(ctx, &emptypb.Empty{})
	return err
}

// SyncProjects ...
func SyncProjects(ctxs ...context.Context) (err error) {
	return apsClient.SyncProjects(ctxs...)
}

// SyncProjects ...
func (ph *PoolHandler) SyncProjects(ctxs ...context.Context) (err error) {
	c := &client{}
	defer ph.use(c)()
	return syncProjects(*c, ctxs...)
}

// SyncProjects ...
func (cp *ConnProvider) SyncProjects(ctxs ...context.Context) (err error) {
	return syncProjects(cp.use(), ctxs...)
}
