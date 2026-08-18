package integration

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"environment-sample-platform/internal/repository"
	"environment-sample-platform/internal/service"
	"environment-sample-platform/internal/worker"
)

func TestAssignmentWorkerLeavesEndedAssignmentsPlanned(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "field_agent")
	now := time.Now().UTC()
	svc := service.New(repository.NewPostgres(pool))
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreatePlanRequest{Code: "ENDED-PLAN", Name: "Ended", Timezone: "UTC", StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: operator, Sites: []repository.SiteInput{{Code: "ENDED-SITE", Address: "A", RequiredSamples: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(plan.Plan.ID, plan.SiteIDs[0], operator, now.Add(-2*time.Hour), now.Add(-time.Hour))
	if err := repository.NewPostgres(pool).CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	runCtx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	_ = worker.NewAssignmentWorker(repository.NewPostgres(pool), time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)), nil).Run(runCtx)
	var status string
	if err := pool.QueryRow(ctx, "SELECT status FROM assignments WHERE id=$1", assignment.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "planned" {
		t.Fatalf("status=%s", status)
	}
}
