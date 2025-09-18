package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func createModuleCategory(c client, input *pb.ModuleCategoryInfo, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCategoryCRUDControllerClient(c.conn).CreateModuleCategory(ctx, input)
	return output, err
}

// CreateModuleCategory ...
func CreateModuleCategory(input *pb.ModuleCategoryInfo, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	return apsClient.CreateModuleCategory(input, ctxs...)
}

// CreateModuleCategory ...
func (ph *PoolHandler) CreateModuleCategory(input *pb.ModuleCategoryInfo, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return createModuleCategory(*c, input, ctxs...)
}

// CreateModuleCategory ...
func (cp *ConnProvider) CreateModuleCategory(input *pb.ModuleCategoryInfo, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	return createModuleCategory(cp.use(), input, ctxs...)
}
