package broadcast_transport_worker

import (
	"context"
	"time"
)

type Failure struct {
	TelegramID int64
	Err        error
}

type Report struct {
	Total     int
	Delivered int
	Failed    []Failure
}

func (r Report) Interrupted() bool {
	return r.Delivered+len(r.Failed) < r.Total
}

func broadcast(
	ctx context.Context,
	sender Sender,
	ids []int64,
	text string,
	pause time.Duration,
) Report {
	report := Report{Total: len(ids)}

	for i, id := range ids {
		if i > 0 {
			select {
			case <-ctx.Done():
				return report
			case <-time.After(pause):
			}
		}

		if err := deliver(ctx, sender, id, text); err != nil {
			if ctx.Err() != nil {
				return report
			}
			report.Failed = append(report.Failed, Failure{TelegramID: id, Err: err})
			continue
		}

		report.Delivered++
	}

	return report
}
