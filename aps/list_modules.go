package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func listModules(c client, input *pb.ListWithLanguageInput, ctxs ...context.Context) (output *pb.ListModulesOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCRUDControllerClient(c.conn).ListModules(ctx, input)
	return output, err
}

// ListModules ...
func ListModules(input *pb.ListWithLanguageInput, ctxs ...context.Context) (output *pb.ListModulesOutput, err error) {
	return apsClient.ListModules(input, ctxs...)
}

// ListModules ...
func (ph *PoolHandler) ListModules(input *pb.ListWithLanguageInput, ctxs ...context.Context) (output *pb.ListModulesOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listModules(*c, input, ctxs...)
}

// ListModules ...
func (cp *ConnProvider) ListModules(input *pb.ListWithLanguageInput, ctxs ...context.Context) (output *pb.ListModulesOutput, err error) {
	return listModules(cp.use(), input, ctxs...)
}
