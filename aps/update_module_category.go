package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func updateModuleCategory(c client, input *pb.UpdateModuleCategoryInput, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCategoryCRUDControllerClient(c.conn).UpdateModuleCategory(ctx, input)
	return output, err
}

// UpdateModuleCategory ...
func UpdateModuleCategory(input *pb.UpdateModuleCategoryInput, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	return apsClient.UpdateModuleCategory(input, ctxs...)
}

// UpdateModuleCategory ...
func (ph *PoolHandler) UpdateModuleCategory(input *pb.UpdateModuleCategoryInput, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return updateModuleCategory(*c, input, ctxs...)
}

// UpdateModuleCategory ...
func (cp *ConnProvider) UpdateModuleCategory(input *pb.UpdateModuleCategoryInput, ctxs ...context.Context) (output *pb.ModuleCategoryInfo, err error) {
	return updateModuleCategory(cp.use(), input, ctxs...)
}
