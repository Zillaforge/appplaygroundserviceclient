package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func updateApplication(c client, input *pb.UpdateApplicationInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewApplicationCRUDControllerClient(c.conn).UpdateApplication(ctx, input)
	return output, err
}

// UpdateApplication ...
func UpdateApplication(input *pb.UpdateApplicationInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	return apsClient.UpdateApplication(input, ctxs...)
}

// UpdateApplication ...
func (ph *PoolHandler) UpdateApplication(input *pb.UpdateApplicationInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return updateApplication(*c, input, ctxs...)
}

// UpdateApplication ...
func (cp *ConnProvider) UpdateApplication(input *pb.UpdateApplicationInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	return updateApplication(cp.use(), input, ctxs...)
}
