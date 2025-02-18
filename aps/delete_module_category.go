package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func deleteModuleCategory(c client, input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCategoryCRUDControllerClient(c.conn).DeleteModuleCategory(ctx, input)
	return output, err
}

// DeleteModuleCategory ...
func DeleteModuleCategory(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return apsClient.DeleteModuleCategory(input, ctxs...)
}

// DeleteModuleCategory ...
func (ph *PoolHandler) DeleteModuleCategory(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return deleteModuleCategory(*c, input, ctxs...)
}

// DeleteModuleCategory ...
func (cp *ConnProvider) DeleteModuleCategory(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return deleteModuleCategory(cp.use(), input, ctxs...)
}
