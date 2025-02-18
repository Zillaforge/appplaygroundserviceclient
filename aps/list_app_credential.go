package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func listAppCredentials(c client, input *pb.ListInput, ctxs ...context.Context) (output *pb.ListAppCredentialsOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewAppCredentialCRUDControllerClient(c.conn).ListAppCredentials(ctx, input)
	return output, err
}

// ListApplications ...
func ListAppCredentials(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListAppCredentialsOutput, err error) {
	return apsClient.ListAppCredentials(input, ctxs...)
}

// ListApplications ...
func (ph *PoolHandler) ListAppCredentials(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListAppCredentialsOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return listAppCredentials(*c, input, ctxs...)
}

// ListApplications ...
func (cp *ConnProvider) ListAppCredentials(input *pb.ListInput, ctxs ...context.Context) (output *pb.ListAppCredentialsOutput, err error) {
	return listAppCredentials(cp.use(), input, ctxs...)
}
