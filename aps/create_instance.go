package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func createInstance(c client, input *pb.InstanceInfo, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewInstanceCRUDControllerClient(c.conn).CreateInstance(ctx, input)
	return output, err
}

// CreateInstance ...
func CreateInstance(input *pb.InstanceInfo, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return apsClient.CreateInstance(input, ctxs...)
}

// CreateInstance ...
func (ph *PoolHandler) CreateInstance(input *pb.InstanceInfo, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return createInstance(*c, input, ctxs...)
}

// CreateInstance ...
func (cp *ConnProvider) CreateInstance(input *pb.InstanceInfo, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return createInstance(cp.use(), input, ctxs...)
}
