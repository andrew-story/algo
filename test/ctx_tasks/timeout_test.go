package ctx_tasks

import (
	"context"
	"golang-algo/ctx_tasks"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTaskWithTimeout(t *testing.T) {
	testTable := []struct {
		taskName    string
		timeout     int
		timeToSleep int
		needError   bool
	}{
		{
			taskName:    "Nil error",
			timeout:     2,
			timeToSleep: 1,
			needError:   false,
		},
		{
			taskName:    "Timeout error",
			timeout:     1,
			timeToSleep: 2,
			needError:   true,
		},
		{
			taskName:    "Same time",
			timeout:     1,
			timeToSleep: 1,
			needError:   false,
		},
	}

	for _, tt := range testTable {
		t.Run(tt.taskName, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*time.Duration(tt.timeout))
			defer cancel()
			_, err := ctx_tasks.TaskWithTimeout(ctx, tt.timeToSleep)
			hasError := err != nil
			assert.Equal(t, tt.needError, hasError)
		})
	}
}
