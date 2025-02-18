package aps

import (
	"context"

	"pegasus-cloud.com/aes/appplaygroundserviceclient/pb"
	"pegasus-cloud.com/aes/appplaygroundserviceclient/utility"
)

func createModuleAclBatch(c client, input *pb.ModuleAclBatchInfo, ctxs ...context.Context) (output *pb.ModuleAclBatchInfo, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewModuleAclCRUDControllerClient(c.conn).CreateModuleAclBatch(ctx, input)
	return output, err
}

// CreateModuleAcl ...
func CreateModuleAclBatch(input *pb.ModuleAclBatchInfo, ctxs ...context.Context) (output *pb.ModuleAclBatchInfo, err error) {
	return apsClient.CreateModuleAclBatch(input, ctxs...)
}

// CreateModuleAcl ...
func (ph *PoolHandler) CreateModuleAclBatch(input *pb.ModuleAclBatchInfo, ctxs ...context.Context) (output *pb.ModuleAclBatchInfo, err error) {
	c := &client{}
	defer ph.use(c)()
	return createModuleAclBatch(*c, input, ctxs...)
}

// CreateModuleAcl ...
func (cp *ConnProvider) CreateModuleAclBatch(input *pb.ModuleAclBatchInfo, ctxs ...context.Context) (output *pb.ModuleAclBatchInfo, err error) {
	return createModuleAclBatch(cp.use(), input, ctxs...)
}
