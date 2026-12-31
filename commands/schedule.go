package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.CheckBlocklists{}).EveryThirtyMinutes()
	s.Job(jobs.CheckDNSHealth{}).EveryThirtyMinutes()
	s.Job(jobs.CheckIPReverseDNS{}).EveryThirtyMinutes()
}
