package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func getModuleCategory(c client, input *pb.GetInput, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCategoryCRUDControllerClient(c.conn).GetModuleCategory(ctx, input)
	return output, err
}

// GetModuleCategory ...
func GetModuleCategory(input *pb.GetInput, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	return apsClient.GetModuleCategory(input, ctxs...)
}

// GetModuleCategory ...
func (ph *PoolHandler) GetModuleCategory(input *pb.GetInput, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return getModuleCategory(*c, input, ctxs...)
}

// GetModuleCategory ...
func (cp *ConnProvider) GetModuleCategory(input *pb.GetInput, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	return getModuleCategory(cp.use(), input, ctxs...)
}
