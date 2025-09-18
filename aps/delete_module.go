package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func deleteModule(c client, input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCRUDControllerClient(c.conn).DeleteModule(ctx, input)
	return output, err
}

// DeleteModule ...
func DeleteModule(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return apsClient.DeleteModule(input, ctxs...)
}

// DeleteModule ...
func (ph *PoolHandler) DeleteModule(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return deleteModule(*c, input, ctxs...)
}

// DeleteModule ...
func (cp *ConnProvider) DeleteModule(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return deleteModule(cp.use(), input, ctxs...)
}
