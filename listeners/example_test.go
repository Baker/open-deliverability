package listeners

import (
	"context"
	"testing"

	"app/events"
)

func TestHandleExampleAcceptsTheEvent(t *testing.T) {
	if err := HandleExample(context.Background(), events.ExampleEvent{ID: 7}); err != nil {
		t.Fatal(err)
	}
}
