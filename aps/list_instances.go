package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func listInstances(c client, input *pb.ListInput, ctxs ...context.Context) (output *pb.ListInstancesOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewInstanceCRUDControllerClient(c.conn).ListInstances(ctx, input)
	return output, err
}

// ListInstances ...
func ListInstances(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListInstancesOutput, err error) {
	return apsClient.ListInstances(input, ctxs...)
}

// ListInstances ...
func (ph *PoolHandler) ListInstances(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListInstancesOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listInstances(*c, input, ctxs...)
}

// ListInstances ...
func (cp *ConnProvider) ListInstances(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListInstancesOutput, err error) {
	return listInstances(cp.use(), input, ctxs...)
}
