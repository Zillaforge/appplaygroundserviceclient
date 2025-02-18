package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func createModule(c client, input *pb.ModuleInfo, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCRUDControllerClient(c.conn).CreateModule(ctx, input)
	return output, err
}

// CreateModule ...
func CreateModule(input *pb.ModuleInfo, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	return apsClient.CreateModule(input, ctxs...)
}

// CreateModule ...
func (ph *PoolHandler) CreateModule(input *pb.ModuleInfo, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return createModule(*c, input, ctxs...)
}

// CreateModule ...
func (cp *ConnProvider) CreateModule(input *pb.ModuleInfo, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	return createModule(cp.use(), input, ctxs...)
}
