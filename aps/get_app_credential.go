package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func getAppCredential(c client, input *pb.GetAppCredentialInput, ctxs ...context.Context) (output *pb.AppCredentialInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewAppCredentialCRUDControllerClient(c.conn).GetAppCredential(ctx, input)
	return output, err
}

// GetApplication ...
func GetAppCredential(input *pb.GetAppCredentialInput, ctxs ...context.Context) (output *pb.AppCredentialInfo, err error) {
	return apsClient.GetAppCredential(input, ctxs...)
}

// GetApplication ...
func (ph *PoolHandler) GetAppCredential(input *pb.GetAppCredentialInput, ctxs ...context.Context) (output *pb.AppCredentialInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return getAppCredential(*c, input, ctxs...)
}

// GetApplication ...
func (cp *ConnProvider) GetAppCredential(input *pb.GetAppCredentialInput, ctxs ...context.Context) (output *pb.AppCredentialInfo, err error) {
	return getAppCredential(cp.use(), input, ctxs...)
}
