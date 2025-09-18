package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func listModuleAcls(c client, input *pb.ListInput, ctxs ...context.Context) (output *pb.ListModuleAclsOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleAclCRUDControllerClient(c.conn).ListModuleAcls(ctx, input)
	return output, err
}

// ListModuleAcls ...
func ListModuleAcls(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListModuleAclsOutput, err error) {
	return apsClient.ListModuleAcls(input, ctxs...)
}

// ListModuleAcls ...
func (ph *PoolHandler) ListModuleAcls(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListModuleAclsOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listModuleAcls(*c, input, ctxs...)
}

// ListModuleAcls ...
func (cp *ConnProvider) ListModuleAcls(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListModuleAclsOutput, err error) {
	return listModuleAcls(cp.use(), input, ctxs...)
}
