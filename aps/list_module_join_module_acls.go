package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func listModuleJoinModuleAcls(c client, input *pb.ListModuleJoinModuleAclsInput, ctxs ...context.Context) (output *pb.ListModuleJoinModuleAclsOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleJoinModuleAclCRUDControllerClient(c.conn).ListModuleJoinModuleAcls(ctx, input)
	return output, err
}

// ListModuleJoinModuleAcls ...
func ListModuleJoinModuleAcls(input *pb.ListModuleJoinModuleAclsInput, ctxs ...context.Context) (output *pb.ListModuleJoinModuleAclsOutput, err error) {
	return apsClient.ListModuleJoinModuleAcls(input, ctxs...)
}

// ListModuleJoinModuleAcls ...
func (ph *PoolHandler) ListModuleJoinModuleAcls(input *pb.ListModuleJoinModuleAclsInput, ctxs ...context.Context) (output *pb.ListModuleJoinModuleAclsOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listModuleJoinModuleAcls(*c, input, ctxs...)
}

// ListModuleJoinModuleAcls ...
func (cp *ConnProvider) ListModuleJoinModuleAcls(input *pb.ListModuleJoinModuleAclsInput, ctxs ...context.Context) (output *pb.ListModuleJoinModuleAclsOutput, err error) {
	return listModuleJoinModuleAcls(cp.use(), input, ctxs...)
}
