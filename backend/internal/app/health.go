package app

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type HealthResponse struct {
	Status    string    `json:"status" example:"ok"`
	Timestamp time.Time `json:"timestamp"`
}

type ReadinessChecks struct {
	Database string `json:"database" enum:"up,down"`
	Redis    string `json:"redis" enum:"up,down,disabled" doc:"Redis only backs rate limits (fail-open), so it never fails the probe."`
}

type ReadinessResponse struct {
	Status    string          `json:"status" enum:"ok,error,draining"`
	Timestamp time.Time       `json:"timestamp"`
	Checks    ReadinessChecks `json:"checks"`
}

type readinessOutput struct {
	Status int
	Body   ReadinessResponse
}

// registerHealth adds the probes for load balancers and orchestrators. They
// are never rate limited and not logged.
func registerHealth(api huma.API, a *App) {
	huma.Register(api, huma.Operation{
		OperationID: "liveness", Method: http.MethodGet, Path: "/health", Tags: []string{"health"},
		Summary: "Liveness probe: the process is up (no dependencies checked)",
	}, func(context.Context, *struct{}) (*struct{ Body HealthResponse }, error) {
		return &struct{ Body HealthResponse }{HealthResponse{Status: "ok", Timestamp: time.Now().UTC()}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "readiness", Method: http.MethodGet, Path: "/health/ready", Tags: []string{"health"},
		Summary: "Readiness probe: 503 when the database is down or the instance is shutting down",
		Responses: map[string]*huma.Response{
			"503": {Description: "Not ready", Content: map[string]*huma.MediaType{
				"application/json": {Schema: &huma.Schema{Ref: "#/components/schemas/ReadinessResponse"}},
			}},
		},
	}, func(ctx context.Context, _ *struct{}) (*readinessOutput, error) {
		out := &readinessOutput{Status: http.StatusOK, Body: ReadinessResponse{
			Status: "ok", Timestamp: time.Now().UTC(), Checks: ReadinessChecks{Database: "up", Redis: "disabled"},
		}}
		if a.Redis != nil {
			out.Body.Checks.Redis = "up"
			if err := a.Redis.Ping(ctx).Err(); err != nil {
				out.Body.Checks.Redis = "down"
			}
		}
		if err := a.ping(ctx); err != nil {
			out.Body.Checks.Database = "down"
			out.Status, out.Body.Status = http.StatusServiceUnavailable, "error"
		}
		// During shutdown: the load balancer stops sending traffic while
		// requests in flight finish.
		if a.Lifecycle.IsDraining() {
			out.Status, out.Body.Status = http.StatusServiceUnavailable, "draining"
		}
		return out, nil
	})
}
