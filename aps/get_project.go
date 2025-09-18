package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func getProject(c client, input *pb.GetInput, ctxs ...context.Context) (output *pb.ProjectInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewProjectCRUDControllerClient(c.conn).GetProject(ctx, input)
	return output, err
}

// GetProject ...
func GetProject(input *pb.GetInput, ctxs ...context.Context) (output *pb.ProjectInfo, err error) {
	return apsClient.GetProject(input, ctxs...)
}

// GetProject ...
func (ph *PoolHandler) GetProject(input *pb.GetInput, ctxs ...context.Context) (output *pb.ProjectInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return getProject(*c, input, ctxs...)
}

// GetProject ...
func (cp *ConnProvider) GetProject(input *pb.GetInput, ctxs ...context.Context) (output *pb.ProjectInfo, err error) {
	return getProject(cp.use(), input, ctxs...)
}
