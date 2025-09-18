package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func disassociateFloatingIP(c client, input *pb.UpdateFIPInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewInstanceCRUDControllerClient(c.conn).DisassociateFloatingIP(ctx, input)
	return output, err
}

// DisassociateFloatingIP ...
func DisassociateFloatingIP(input *pb.UpdateFIPInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return apsClient.DisassociateFloatingIP(input, ctxs...)
}

// DisassociateFloatingIP ...
func (ph *PoolHandler) DisassociateFloatingIP(input *pb.UpdateFIPInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	c := &client{}
	defer ph.use(c)()
	return disassociateFloatingIP(*c, input, ctxs...)
}

// DisassociateFloatingIP ...
func (cp *ConnProvider) DisassociateFloatingIP(input *pb.UpdateFIPInput, ctxs ...context.Context) (output *pb.InstanceDetail, err error) {
	return disassociateFloatingIP(cp.use(), input, ctxs...)
}
