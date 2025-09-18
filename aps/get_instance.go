package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func getInstance(c client, input *pb.GetInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewInstanceCRUDControllerClient(c.conn).GetInstance(ctx, input)
	return output, err
}

// GetInstance ...
func GetInstance(input *pb.GetInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return apsClient.GetInstance(input, ctxs...)
}

// GetInstance ...
func (ph *PoolHandler) GetInstance(input *pb.GetInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return getInstance(*c, input, ctxs...)
}

// GetInstance ...
func (cp *ConnProvider) GetInstance(input *pb.GetInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return getInstance(cp.use(), input, ctxs...)
}
