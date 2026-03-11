package workflows

import "context"

type BaseWorkflowRequest struct {
	Context context.Context
	Request *BaseWorkflowRequest
}
type BaseWorkflowResponse struct {
	Context  context.Context
	Response *BaseWorkflowResponse
}

type BaseWorkflowApi interface {
	Execute(ctx context.Context, request *BaseWorkflowRequest) (*BaseWorkflowResponse, error)
}
