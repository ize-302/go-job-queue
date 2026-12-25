package jobs

import (
	"context"
	"errors"
	"log/slog"

	"cloud-platform-aws/app/internal/common"

	"github.com/danielgtaylor/huma/v2"
)

type JobService struct {
	Store  Queue
	Logger *slog.Logger
}

func NewJobService(store Queue, logger *slog.Logger) *JobService {
	return &JobService{Store: store, Logger: logger}
}

func (s *JobService) CreateJob(ctx context.Context, input *CreateJobRequest) (*common.BaseResponseBody[JobResponse], error) {
	job, err := s.Store.Enqueue(ctx, input.Body.Type, input.Body.Payload)
	if err != nil {
		s.Logger.Error("failed to enqueue job", "error", err)
		return nil, huma.Error500InternalServerError("failed to create job")
	}

	s.Logger.Info("job enqueued", "job_id", job.ID, "type", job.JobType)

	resp := &common.BaseResponseBody[JobResponse]{}
	resp.Body.Data = toJobResponse(job)
	resp.Body.Status = true
	resp.Body.Message = "Job enqueued successfully"
	return resp, nil
}

func (s *JobService) GetJob(ctx context.Context, input *GetJobParams) (*common.BaseResponseBody[JobResponse], error) {
	job, err := s.Store.GetByID(ctx, input.ID)
	if errors.Is(err, ErrNotFound) {
		return nil, huma.Error404NotFound("job not found")
	}
	if err != nil {
		s.Logger.Error("failed to fetch job", "job_id", input.ID, "error", err)
		return nil, huma.Error500InternalServerError("failed to fetch job")
	}

	resp := &common.BaseResponseBody[JobResponse]{}
	resp.Body.Data = toJobResponse(job)
	resp.Body.Status = true
	resp.Body.Message = "Job fetched successfully"
	return resp, nil
}
