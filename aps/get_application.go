package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func getApplication(c client, input *pb.GetWithLanguageInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewApplicationCRUDControllerClient(c.conn).GetApplication(ctx, input)
	return output, err
}

// GetApplication ...
func GetApplication(input *pb.GetWithLanguageInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	return apsClient.GetApplication(input, ctxs...)
}

// GetApplication ...
func (ph *PoolHandler) GetApplication(input *pb.GetWithLanguageInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return getApplication(*c, input, ctxs...)
}

// GetApplication ...
func (cp *ConnProvider) GetApplication(input *pb.GetWithLanguageInput, ctxs ...context.Context) (output *pb.ApplicationDetail, err error) {
	return getApplication(cp.use(), input, ctxs...)
}
