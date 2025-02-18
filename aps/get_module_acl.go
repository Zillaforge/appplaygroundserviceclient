package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func getModuleAcl(c client, input *pb.GetInput, ctxs ...context.Context) (output *pb.ModuleAclInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleAclCRUDControllerClient(c.conn).GetModuleAcl(ctx, input)
	return output, err
}

// GetModuleAcl ...
func GetModuleAcl(input *pb.GetInput, ctxs ...context.Context) (output *pb.ModuleAclInfo, err error) {
	return apsClient.GetModuleAcl(input, ctxs...)
}

// GetModuleAcl ...
func (ph *PoolHandler) GetModuleAcl(input *pb.GetInput, ctxs ...context.Context) (output *pb.ModuleAclInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return getModuleAcl(*c, input, ctxs...)
}

// GetModuleAcl ...
func (cp *ConnProvider) GetModuleAcl(input *pb.GetInput, ctxs ...context.Context) (output *pb.ModuleAclInfo, err error) {
	return getModuleAcl(cp.use(), input, ctxs...)
}
