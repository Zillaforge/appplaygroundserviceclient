package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func associateFloatingIP(c client, input *pb.UpdateFIPInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewInstanceCRUDControllerClient(c.conn).AssociateFloatingIP(ctx, input)
	return output, err
}

// AssociateFloatingIP ...
func AssociateFloatingIP(input *pb.UpdateFIPInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return apsClient.AssociateFloatingIP(input, ctxs...)
}

// AssociateFloatingIP ...
func (ph *PoolHandler) AssociateFloatingIP(input *pb.UpdateFIPInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return associateFloatingIP(*c, input, ctxs...)
}

// AssociateFloatingIP ...
func (cp *ConnProvider) AssociateFloatingIP(input *pb.UpdateFIPInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return associateFloatingIP(cp.use(), input, ctxs...)
}
