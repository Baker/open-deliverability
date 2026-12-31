package commands

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/schedule"
)

func TestCheckZoneHealthScheduledWithoutOverlapping(t *testing.T) {
	s := schedule.New(schedule.Config{Cache: cache.New(cache.NewMemoryStore(), "test_")})
	Schedule(context.Background(), s)
	listed, err := s.List(context.Background(), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range listed {
		if strings.Contains(task.Name, "CheckZoneHealth") && !task.WithoutOverlapping {
			t.Fatalf("CheckZoneHealth overlap = %#v", task)
		}
	}
}
