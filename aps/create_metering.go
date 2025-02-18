package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func createMetering(c client, input *pb.MeteringInfo, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewMeteringCRUDControllerClient(c.conn).CreateMetering(ctx, input)
	return output, err
}

// CreateMetering ...
func CreateMetering(input *pb.MeteringInfo, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	return apsClient.CreateMetering(input, ctxs...)
}

// CreateMetering ...
func (ph *PoolHandler) CreateMetering(input *pb.MeteringInfo, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return createMetering(*c, input, ctxs...)
}

// CreateMetering ...
func (cp *ConnProvider) CreateMetering(input *pb.MeteringInfo, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	return createMetering(cp.use(), input, ctxs...)
}
