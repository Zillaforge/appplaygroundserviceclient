package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func listApplications(c client, input *pb.ListWithLanguageInput, ctxs ...context.Context) (output *pb.ListApplicationsOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewApplicationCRUDControllerClient(c.conn).ListApplications(ctx, input)
	return output, err
}

// ListApplications ...
func ListApplications(input *pb.ListWithLanguageInput, ctxs ...context.Context) (output *pb.ListApplicationsOutput, err error) {
	return apsClient.ListApplications(input, ctxs...)
}

// ListApplications ...
func (ph *PoolHandler) ListApplications(input *pb.ListWithLanguageInput, ctxs ...context.Context) (output *pb.ListApplicationsOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listApplications(*c, input, ctxs...)
}

// ListApplications ...
func (cp *ConnProvider) ListApplications(input *pb.ListWithLanguageInput, ctxs ...context.Context) (output *pb.ListApplicationsOutput, err error) {
	return listApplications(cp.use(), input, ctxs...)
}
