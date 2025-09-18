package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func getMetering(c client, input *pb.GetInput, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewMeteringCRUDControllerClient(c.conn).GetMetering(ctx, input)
	return output, err
}

// GetMetering ...
func GetMetering(input *pb.GetInput, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	return apsClient.GetMetering(input, ctxs...)
}

// GetMetering ...
func (ph *PoolHandler) GetMetering(input *pb.GetInput, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return getMetering(*c, input, ctxs...)
}

// GetMetering ...
func (cp *ConnProvider) GetMetering(input *pb.GetInput, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	return getMetering(cp.use(), input, ctxs...)
}
