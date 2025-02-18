package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func updateInstance(c client, input *pb.UpdateInstanceInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewInstanceCRUDControllerClient(c.conn).UpdateInstance(ctx, input)
	return output, err
}

// UpdateInstance ...
func UpdateInstance(input *pb.UpdateInstanceInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return apsClient.UpdateInstance(input, ctxs...)
}

// UpdateInstance ...
func (ph *PoolHandler) UpdateInstance(input *pb.UpdateInstanceInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return updateInstance(*c, input, ctxs...)
}

// UpdateInstance ...
func (cp *ConnProvider) UpdateInstance(input *pb.UpdateInstanceInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return updateInstance(cp.use(), input, ctxs...)
}
