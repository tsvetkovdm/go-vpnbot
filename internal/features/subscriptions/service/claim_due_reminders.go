package subscriptions_service

import (
	"context"
	"fmt"
	"time"

	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
)

const (
	reminderWindowStartHour = 12
	reminderWindowEndHour   = 21
)

func (s *SubscriptionsService) ClaimDueReminders(
	ctx context.Context,
	now time.Time,
) ([]domain.DueReminder, error) {
	if !inReminderWindow(now) {
		return nil, nil
	}

	var result []domain.DueReminder

	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		lastDay, err := s.subscriptionsRepository.ClaimDueReminders(ctx, domain.ReminderKindLastDay)
		if err != nil {
			return err
		}

		threeDays, err := s.subscriptionsRepository.ClaimDueReminders(ctx, domain.ReminderKindThreeDays)
		if err != nil {
			return err
		}

		result = append(lastDay, threeDays...)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("claim due reminders: %w", err)
	}

	return result, nil
}

func inReminderWindow(now time.Time) bool {
	hour := now.Hour()
	return hour >= reminderWindowStartHour && hour < reminderWindowEndHour
}
