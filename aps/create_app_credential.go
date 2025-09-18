package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func createAppCredential(c client, input *pb.AppCredentialInfo, ctxs ...context.Context) (output *pb.AppCredentialInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewAppCredentialCRUDControllerClient(c.conn).CreateAppCredential(ctx, input)
	return output, err
}

// CreateApplication ...
func CreateAppCredential(input *pb.AppCredentialInfo, ctxs ...context.Context) (output *pb.AppCredentialInfo, err error) {
	return apsClient.CreateAppCredential(input, ctxs...)
}

// CreateApplication ...
func (ph *PoolHandler) CreateAppCredential(input *pb.AppCredentialInfo, ctxs ...context.Context) (output *pb.AppCredentialInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return createAppCredential(*c, input, ctxs...)
}

// CreateApplication ...
func (cp *ConnProvider) CreateAppCredential(input *pb.AppCredentialInfo, ctxs ...context.Context) (output *pb.AppCredentialInfo, err error) {
	return createAppCredential(cp.use(), input, ctxs...)
}
