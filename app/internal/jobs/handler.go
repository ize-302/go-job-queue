package jobs

import (
	"context"
	"net/http"

	"cloud-platform-aws/app/internal/common"

	"github.com/danielgtaylor/huma/v2"
)

type JobHandler struct {
	APIGroup   *huma.Group
	JobService *JobService
}

func NewJobHandler(apiGroup *huma.Group, jobService *JobService) *JobHandler {
	return &JobHandler{APIGroup: apiGroup, JobService: jobService}
}

func (h *JobHandler) RegisterRoutes() {
	jobsGroup := huma.NewGroup(h.APIGroup, "/jobs")

	huma.Register(jobsGroup, huma.Operation{
		OperationID:   "create-job",
		Path:          "",
		Method:        http.MethodPost,
		Summary:       "Enqueue a job",
		Description:   "Persists a new pending job to be picked up by a background worker.",
		DefaultStatus: http.StatusCreated,
		MaxBodyBytes:  1 << 20, // 1 MB max body
		Tags:          []string{"Jobs"},
	}, func(ctx context.Context, input *CreateJobRequest) (*common.BaseResponseBody[JobResponse], error) {
		return h.JobService.CreateJob(ctx, input)
	})

	huma.Register(jobsGroup, huma.Operation{
		OperationID:   "get-job",
		Path:          "/{id}",
		Method:        http.MethodGet,
		Summary:       "Get a job",
		Description:   "Fetches a single job and its current status by numeric ID.",
		DefaultStatus: http.StatusOK,
		Tags:          []string{"Jobs"},
	}, func(ctx context.Context, input *GetJobParams) (*common.BaseResponseBody[JobResponse], error) {
		return h.JobService.GetJob(ctx, input)
	})
}
