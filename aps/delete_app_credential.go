package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func deleteAppCredential(c client, input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewAppCredentialCRUDControllerClient(c.conn).DeleteAppCredential(ctx, input)
	return output, err
}

// DeleteApplication ...
func DeleteAppCredential(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return apsClient.DeleteAppCredential(input, ctxs...)
}

// DeleteApplication ...
func (ph *PoolHandler) DeleteAppCredential(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return deleteAppCredential(*c, input, ctxs...)
}

// DeleteApplication ...
func (cp *ConnProvider) DeleteAppCredential(input *pb.DeleteInput, ctxs ...context.Context) (output *pb.DeleteOutput, err error) {
	return deleteAppCredential(cp.use(), input, ctxs...)
}
