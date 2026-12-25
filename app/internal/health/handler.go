// Package health registers liveness and readiness probe endpoints.
package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"cloud-platform-aws/app/internal/common"

	"github.com/danielgtaylor/huma/v2"
)

// Pinger abstracts database reachability checks for readiness probes.
type Pinger interface {
	Ping(ctx context.Context) error
}

type LivenessResponse struct {
	Status string `json:"status"`
	Env    string `json:"env"`
}

type ReadinessResponse struct {
	Status string `json:"status"`
}

type HealthHandler struct {
	API    huma.API
	DB     Pinger
	AppEnv string
	Logger *slog.Logger
}

func NewHealthHandler(api huma.API, db Pinger, appEnv string, logger *slog.Logger) *HealthHandler {
	return &HealthHandler{
		API:    api,
		DB:     db,
		AppEnv: appEnv,
		Logger: logger,
	}
}

func (h *HealthHandler) RegisterRoutes() {
	// Liveness probe: never touches Postgres so DB blips do not cause restart loops
	huma.Register(h.API, huma.Operation{
		OperationID:   "liveness-check",
		Path:          "/healthz",
		Method:        http.MethodGet,
		Summary:       "Liveness probe",
		Description:   "Reports whether the API process is alive without querying Postgres.",
		DefaultStatus: http.StatusOK,
		Tags:          []string{"Health"},
	}, func(ctx context.Context, input *struct{}) (*common.BaseResponseBody[LivenessResponse], error) {
		resp := &common.BaseResponseBody[LivenessResponse]{}
		resp.Body.Data = LivenessResponse{
			Status: "ok",
			Env:    h.AppEnv,
		}
		resp.Body.Status = true
		resp.Body.Message = "service is alive"
		return resp, nil
	})

	// Readiness probe: verifies database connectivity within 2 seconds
	huma.Register(h.API, huma.Operation{
		OperationID:   "readiness-check",
		Path:          "/readyz",
		Method:        http.MethodGet,
		Summary:       "Readiness probe",
		Description:   "Verifies Postgres connectivity within 2 seconds.",
		DefaultStatus: http.StatusOK,
		Tags:          []string{"Health"},
	}, func(ctx context.Context, input *struct{}) (*common.BaseResponseBody[ReadinessResponse], error) {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		if err := h.DB.Ping(pingCtx); err != nil {
			h.Logger.Warn("readiness check failed", "error", err)
			return nil, huma.Error503ServiceUnavailable("database unreachable")
		}

		resp := &common.BaseResponseBody[ReadinessResponse]{}
		resp.Body.Data = ReadinessResponse{Status: "ready"}
		resp.Body.Status = true
		resp.Body.Message = "service is ready"
		return resp, nil
	})
}
