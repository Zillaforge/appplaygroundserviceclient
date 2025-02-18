package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func deleteProject(c client, input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewProjectCRUDControllerClient(c.conn).DeleteProject(ctx, input)
	return output, err
}

// DeleteProject ...
func DeleteProject(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return apsClient.DeleteProject(input, ctxs...)
}

// DeleteProject ...
func (ph *PoolHandler) DeleteProject(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return deleteProject(*c, input, ctxs...)
}

// DeleteProject ...
func (cp *ConnProvider) DeleteProject(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return deleteProject(cp.use(), input, ctxs...)
}
