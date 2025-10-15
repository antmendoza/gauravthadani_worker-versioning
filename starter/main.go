package main

import (
	"context"
	"github.com/temporalio/samples-go"
	"go.temporal.io/sdk/temporal"
	"log"
	"os"

	"go.temporal.io/sdk/client"
)

func main() {
	// The client is a heavyweight object that should be created once per process.
	clientOptions, err := worker_versioning.ParseClientOptionFlags(os.Args[1:])
	if err != nil {
		log.Fatalf("Invalid arguments: %v", err)
	}
	c, err := client.Dial(clientOptions)
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	//// Check server health status
	//response, err := c.CheckHealth(context.Background(), nil)
	//if err != nil {
	//	log.Fatalln("health check failed: %w", err)
	//
	//}
	//
	//log.Printf("Health check successful - Status: %s", response)

	workflowOptions := client.StartWorkflowOptions{
		ID:        "hello_world_workflowID",
		TaskQueue: "hello-world-apiKey",
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
		},
		//VersioningOverride: &client.PinnedVersioningOverride{
		//	Version: worker.WorkerDeploymentVersion{
		//		DeploymentName: "worker_versioning",
		//		BuildId:        "1",
		//	},
		//},
		VersioningOverride: &client.AutoUpgradeVersioningOverride{},
	}

	we, err := c.ExecuteWorkflow(context.Background(), workflowOptions, worker_versioning.Workflow, "Temporal")
	if err != nil {
		log.Fatalln("Unable to execute workflow", err)
	}

	log.Println("Started workflow", "WorkflowID", we.GetID(), "RunID", we.GetRunID())

	// Synchronously wait for the workflow completion.

	var result string

	err = we.Get(context.Background(), &result)
	if err != nil {
		log.Fatalln("Unable get workflow result", err)
	}
	log.Println("Workflow result:", result)
}
