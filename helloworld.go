package worker_versioning

import (
	"context"
	"errors"
	"go.temporal.io/sdk/temporal"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/workflow"
)

// Workflow is a Hello World workflow definition.
func Workflow(ctx workflow.Context, name string) (string, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval: time.Second * 1,
		},
		VersioningIntent: temporal.VersioningIntentUnspecified,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	logger := workflow.GetLogger(ctx)
	logger.Info("HelloWorld workflow started", "name", name)

	return "", errors.New("explicit failure")

	shouldComplete := false
	selector := workflow.NewSelector(ctx)
	selector.AddReceive(workflow.GetSignalChannel(ctx, "Complete"), func(c workflow.ReceiveChannel, more bool) {
		shouldComplete = true
	})

	var result string
	err := workflow.ExecuteActivity(ctx, Activity, name).Get(ctx, &result)
	if err != nil {
		logger.Error("Activity failed.", "Error", err)
		return "", err
	}

	selector.Select(ctx)
	err = workflow.Await(ctx, func() bool {
		return shouldComplete
	})
	if err != nil {
		return "", err
	}

	logger.Info("HelloWorld workflow completed.", "result", result)

	return result, nil
}

func Activity(ctx context.Context, name string) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Activity", "name", name)

	if activity.GetInfo(ctx).Attempt < 3 {
		return "", errors.New("not yet")
	}
	return "Hello " + name + "!", nil
}
