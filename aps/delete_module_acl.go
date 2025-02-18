package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func deleteModuleAcl(c client, input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleAclCRUDControllerClient(c.conn).DeleteModuleAcl(ctx, input)
	return output, err
}

// DeleteModuleAcl ...
func DeleteModuleAcl(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return apsClient.DeleteModuleAcl(input, ctxs...)
}

// DeleteModuleAcl ...
func (ph *PoolHandler) DeleteModuleAcl(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return deleteModuleAcl(*c, input, ctxs...)
}

// DeleteModuleAcl ...
func (cp *ConnProvider) DeleteModuleAcl(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return deleteModuleAcl(cp.use(), input, ctxs...)
}
