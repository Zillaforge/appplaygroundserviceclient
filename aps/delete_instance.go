package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func deleteInstance(c client, input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewInstanceCRUDControllerClient(c.conn).DeleteInstance(ctx, input)
	return output, err
}

// DeleteInstance ...
func DeleteInstance(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return apsClient.DeleteInstance(input, ctxs...)
}

// DeleteInstance ...
func (ph *PoolHandler) DeleteInstance(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return deleteInstance(*c, input, ctxs...)
}

// DeleteInstance ...
func (cp *ConnProvider) DeleteInstance(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return deleteInstance(cp.use(), input, ctxs...)
}
