package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func updateMetering(c client, input *pb.UpdateMeteringInput, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewMeteringCRUDControllerClient(c.conn).UpdateMetering(ctx, input)
	return output, err
}

// UpdateMetering ...
func UpdateMetering(input *pb.UpdateMeteringInput, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	return apsClient.UpdateMetering(input, ctxs...)
}

// UpdateMetering ...
func (ph *PoolHandler) UpdateMetering(input *pb.UpdateMeteringInput, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return updateMetering(*c, input, ctxs...)
}

// UpdateMetering ...
func (cp *ConnProvider) UpdateMetering(input *pb.UpdateMeteringInput, ctxs ...context.Context) (output *pb.MeteringInfo, err error) {
	return updateMetering(cp.use(), input, ctxs...)
}
