package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func getModule(c client, input *pb.GetWithLanguageInput, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCRUDControllerClient(c.conn).GetModule(ctx, input)
	return output, err
}

// GetModule ...
func GetModule(input *pb.GetWithLanguageInput, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	return apsClient.GetModule(input, ctxs...)
}

// GetModule ...
func (ph *PoolHandler) GetModule(input *pb.GetWithLanguageInput, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return getModule(*c, input, ctxs...)
}

// GetModule ...
func (cp *ConnProvider) GetModule(input *pb.GetWithLanguageInput, ctxs ...context.Context) (output *pb.ModuleDetail, err error) {
	return getModule(cp.use(), input, ctxs...)
}
