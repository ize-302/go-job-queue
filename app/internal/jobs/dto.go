package jobs

import (
	"encoding/json"
	"time"
)

type CreateJobBody struct {
	Type    string          `json:"type" minLength:"1" doc:"Job type identifier" example:"send_email"`
	Payload json.RawMessage `json:"payload,omitempty" required:"false" doc:"Arbitrary JSON payload for the job"`
}

type CreateJobRequest struct {
	Body CreateJobBody
}

type GetJobParams struct {
	ID int64 `path:"id" minimum:"1" doc:"Unique identifier for the job"`
}

type JobResponse struct {
	ID        int64           `json:"id"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	Status    string          `json:"status"`
	Result    string          `json:"result,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func toJobResponse(j Job) JobResponse {
	return JobResponse{
		ID:        j.ID,
		Type:      j.JobType,
		Payload:   j.Payload,
		Status:    j.Status,
		Result:    j.Result,
		CreatedAt: j.CreatedAt,
		UpdatedAt: j.UpdatedAt,
	}
}
