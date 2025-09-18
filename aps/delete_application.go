package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func deleteApplication(c client, input *pb.DeleteApplicationInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewApplicationCRUDControllerClient(c.conn).DeleteApplication(ctx, input)
	return output, err
}

// DeleteApplication ...
func DeleteApplication(input *pb.DeleteApplicationInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return apsClient.DeleteApplication(input, ctxs...)
}

// DeleteApplication ...
func (ph *PoolHandler) DeleteApplication(input *pb.DeleteApplicationInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return deleteApplication(*c, input, ctxs...)
}

// DeleteApplication ...
func (cp *ConnProvider) DeleteApplication(input *pb.DeleteApplicationInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return deleteApplication(cp.use(), input, ctxs...)
}
