package worker

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

var a *Activities

func IngestHNFrontPage(ctx workflow.Context) error {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)
	return workflow.ExecuteActivity(ctx, a.IngestHNFrontPage).Get(ctx, nil)
}
