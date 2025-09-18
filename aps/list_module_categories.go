package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func listModuleCategories(c client, input *pb.ListInput, ctxs ...context.Context) (output *pb.ListModuleCategoriesOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleCategoryCRUDControllerClient(c.conn).ListModuleCategories(ctx, input)
	return output, err
}

// ListModuleCategories ...
func ListModuleCategories(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListModuleCategoriesOutput, err error) {
	return apsClient.ListModuleCategories(input, ctxs...)
}

// ListModuleCategories ...
func (ph *PoolHandler) ListModuleCategories(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListModuleCategoriesOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listModuleCategories(*c, input, ctxs...)
}

// ListModuleCategories ...
func (cp *ConnProvider) ListModuleCategories(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListModuleCategoriesOutput, err error) {
	return listModuleCategories(cp.use(), input, ctxs...)
}
