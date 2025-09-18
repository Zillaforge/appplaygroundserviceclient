package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func listMeterings(c client, input *pb.ListInput, ctxs ...context.Context) (output *pb.ListMeteringsOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewMeteringCRUDControllerClient(c.conn).ListMeterings(ctx, input)
	return output, err
}

// ListMeterings ...
func ListMeterings(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListMeteringsOutput, err error) {
	return apsClient.ListMeterings(input, ctxs...)
}

// ListMeterings ...
func (ph *PoolHandler) ListMeterings(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListMeteringsOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listMeterings(*c, input, ctxs...)
}

// ListMeterings ...
func (cp *ConnProvider) ListMeterings(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListMeteringsOutput, err error) {
	return listMeterings(cp.use(), input, ctxs...)
}
