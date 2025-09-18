package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func createProject(c client, input *pb.ProjectInfo, ctxs ...context.Context) (output *pb.ProjectInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewProjectCRUDControllerClient(c.conn).CreateProject(ctx, input)
	return output, err
}

// CreateProject ...
func CreateProject(input *pb.ProjectInfo, ctxs ...context.Context) (output *pb.ProjectInfo, err error) {
	return apsClient.CreateProject(input, ctxs...)
}

// CreateProject ...
func (ph *PoolHandler) CreateProject(input *pb.ProjectInfo, ctxs ...context.Context) (output *pb.ProjectInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return createProject(*c, input, ctxs...)
}

// CreateProject ...
func (cp *ConnProvider) CreateProject(input *pb.ProjectInfo, ctxs ...context.Context) (output *pb.ProjectInfo, err error) {
	return createProject(cp.use(), input, ctxs...)
}
