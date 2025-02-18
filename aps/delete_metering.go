package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func deleteMetering(c client, input *pb.DeleteMeteringInput, ctxs ...context.Context) (output *pb.DeleteMeteringOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewMeteringCRUDControllerClient(c.conn).DeleteMetering(ctx, input)
	return output, err
}

// DeleteMetering ...
func DeleteMetering(input *pb.DeleteMeteringInput, ctxs ...context.Context) (output *pb.DeleteMeteringOutput, err error) {
	return apsClient.DeleteMetering(input, ctxs...)
}

// DeleteMetering ...
func (ph *PoolHandler) DeleteMetering(input *pb.DeleteMeteringInput, ctxs ...context.Context) (output *pb.DeleteMeteringOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return deleteMetering(*c, input, ctxs...)
}

// DeleteMetering ...
func (cp *ConnProvider) DeleteMetering(input *pb.DeleteMeteringInput, ctxs ...context.Context) (output *pb.DeleteMeteringOutput, err error) {
	return deleteMetering(cp.use(), input, ctxs...)
}
