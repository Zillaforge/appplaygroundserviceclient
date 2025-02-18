package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func updateModule(c client, input *pb.UpdateModuleInput, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCRUDControllerClient(c.conn).UpdateModule(ctx, input)
	return output, err
}

// UpdateModule ...
func UpdateModule(input *pb.UpdateModuleInput, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	return apsClient.UpdateModule(input, ctxs...)
}

// UpdateModule ...
func (ph *PoolHandler) UpdateModule(input *pb.UpdateModuleInput, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return updateModule(*c, input, ctxs...)
}

// UpdateModule ...
func (cp *ConnProvider) UpdateModule(input *pb.UpdateModuleInput, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	return updateModule(cp.use(), input, ctxs...)
}
