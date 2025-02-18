package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func listProjects(c client, input *pb.ListInput, ctxs ...context.Context) (output *pb.ListProjectsOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewProjectCRUDControllerClient(c.conn).ListProjects(ctx, input)
	return output, err
}

// ListProjects ...
func ListProjects(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListProjectsOutput, err error) {
	return apsClient.ListProjects(input, ctxs...)
}

// ListProjects ...
func (ph *PoolHandler) ListProjects(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListProjectsOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listProjects(*c, input, ctxs...)
}

// ListProjects ...
func (cp *ConnProvider) ListProjects(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListProjectsOutput, err error) {
	return listProjects(cp.use(), input, ctxs...)
}
