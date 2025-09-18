package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func createApplication(c client, input *pb.CreateApplicationInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewApplicationCRUDControllerClient(c.conn).CreateApplication(ctx, input)
	return output, err
}

// CreateApplication ...
func CreateApplication(input *pb.CreateApplicationInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	return apsClient.CreateApplication(input, ctxs...)
}

// CreateApplication ...
func (ph *PoolHandler) CreateApplication(input *pb.CreateApplicationInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return createApplication(*c, input, ctxs...)
}

// CreateApplication ...
func (cp *ConnProvider) CreateApplication(input *pb.CreateApplicationInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	return createApplication(cp.use(), input, ctxs...)
}
