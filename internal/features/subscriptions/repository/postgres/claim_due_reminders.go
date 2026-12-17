package subscriptions_postgres_repository

import (
	"context"
	"fmt"

	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
	core_errors "github.com/tsvetkovdm/go-vpnbot/internal/core/errors"
)

const claimLastDayQuery = `
	UPDATE vpnbot.subscriptions AS s
	SET notified_1_day_at = now()
	WHERE s.notified_1_day_at IS NULL
		AND s.expires_at > now()
		AND s.expires_at <= now() + interval '1 day'
		AND EXISTS (SELECT 1 FROM vpnbot.users u WHERE u.id = s.user_id AND u.status = 'active')
	RETURNING ` + subscriptionColumns + `,
		(SELECT u.telegram_id FROM vpnbot.users u WHERE u.id = s.user_id);`

const claimThreeDaysQuery = `
	UPDATE vpnbot.subscriptions AS s
	SET notified_3_day_at = now()
	WHERE s.notified_3_day_at IS NULL
		AND s.expires_at > now() + interval '1 day'
		AND s.expires_at <= now() + interval '3 days'
		AND EXISTS (SELECT 1 FROM vpnbot.users u WHERE u.id = s.user_id AND u.status = 'active')
	RETURNING ` + subscriptionColumns + `,
		(SELECT u.telegram_id FROM vpnbot.users u WHERE u.id = s.user_id);`

func (r *SubscriptionsRepository) ClaimDueReminders(
	ctx context.Context,
	kind domain.ReminderKind,
) ([]domain.DueReminder, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var query string
	switch kind {
	case domain.ReminderKindLastDay:
		query = claimLastDayQuery
	case domain.ReminderKindThreeDays:
		query = claimThreeDaysQuery
	default:
		return nil, fmt.Errorf("reminder kind %q: %w", kind, core_errors.ErrInvalidArgument)
	}

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("claim %s reminders: %w", kind, err)
	}
	defer rows.Close()

	var reminders []domain.DueReminder
	for rows.Next() {
		var telegramID int64
		m, err := scanSubscription(rows, &telegramID)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}

		reminders = append(reminders, domain.DueReminder{
			TelegramID:   telegramID,
			Kind:         kind,
			Subscription: m.toDomain(),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return reminders, nil
}
