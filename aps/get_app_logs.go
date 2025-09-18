package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
	"github.com/Zillaforge/appplaygroundserviceclient/utility"
)

func getAppLogs(c client, input *pb.GetAppLogsInput, ctxs ...context.Context) (output *pb.GetAppLogsOutput, err error) {
	if c.err != nil {
		return output, c.err
	}
	ctx, cancel := context.WithTimeout(utility.GetContext(ctxs...), c.timeout)
	defer cancel()
	output, err = pb.NewApplicationCRUDControllerClient(c.conn).GetAppLogs(ctx, input)
	return output, err
}

// GetAppLogs ...
func GetAppLogs(input *pb.GetAppLogsInput, ctxs ...context.Context) (output *pb.GetAppLogsOutput, err error) {
	return apsClient.GetAppLogs(input, ctxs...)
}

// GetAppLogs ...
func (ph *PoolHandler) GetAppLogs(input *pb.GetAppLogsInput, ctxs ...context.Context) (output *pb.GetAppLogsOutput, err error) {
	c := &client{}
	defer ph.use(c)()
	return getAppLogs(*c, input, ctxs...)
}

// GetAppLogs ...
func (cp *ConnProvider) GetAppLogs(input *pb.GetAppLogsInput, ctxs ...context.Context) (output *pb.GetAppLogsOutput, err error) {
	return getAppLogs(cp.use(), input, ctxs...)
}
