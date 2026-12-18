package subscriptions_service

import (
	"context"
	"errors"
	"fmt"
	"time"

	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
	core_errors "github.com/tsvetkovdm/go-vpnbot/internal/core/errors"
	core_postgres_pool "github.com/tsvetkovdm/go-vpnbot/internal/core/repository/postgres/pool"
)

type SubscriptionsService struct {
	subscriptionsRepository SubscriptionsRepository
	accessSyncer            AccessSyncer
	transactor              core_postgres_pool.Transactor
}

type SubscriptionsRepository interface {
	GetSubscriptionByUserID(
		ctx context.Context,
		userID int64,
	) (domain.Subscription, error)

	CreateSubscription(
		ctx context.Context,
		sub domain.Subscription,
	) (domain.Subscription, error)

	UpdateSubscription(
		ctx context.Context,
		sub domain.Subscription,
	) (domain.Subscription, error)

	GetUserIDByTelegramID(
		ctx context.Context,
		telegramID int64,
	) (int64, error)

	ClaimDueReminders(
		ctx context.Context,
		kind domain.ReminderKind,
	) ([]domain.DueReminder, error)
}

type AccessSyncer interface {
	Trigger()
}

func NewSubscriptionsService(
	subscriptionsRepository SubscriptionsRepository,
	accessSyncer AccessSyncer,
	transactor core_postgres_pool.Transactor,
) *SubscriptionsService {
	return &SubscriptionsService{
		subscriptionsRepository: subscriptionsRepository,
		accessSyncer:            accessSyncer,
		transactor:              transactor,
	}
}

func (s *SubscriptionsService) loadOrNew(
	ctx context.Context,
	userID int64,
	now time.Time,
) (domain.Subscription, bool, error) {
	sub, err := s.subscriptionsRepository.GetSubscriptionByUserID(ctx, userID)
	if errors.Is(err, core_errors.ErrNotFound) {
		return domain.NewSubscription(userID, now), false, nil
	}
	if err != nil {
		return domain.Subscription{}, false, fmt.Errorf("get subscription by user_id=%d: %w", userID, err)
	}
	return sub, true, nil
}

func checkVersion(sub domain.Subscription, found bool, expected int64) error {
	current := int64(0)

	if found {
		current = sub.Version
	}

	if expected != domain.SubscriptionSkipVersionCheck && expected != current {
		return fmt.Errorf("subscription version: expected %d, current %d: %w",
			expected, current, core_errors.ErrConflict)
	}

	return nil
}

func (s *SubscriptionsService) save(
	ctx context.Context,
	sub domain.Subscription,
	found bool,
) (domain.Subscription, error) {
	if found {
		return s.subscriptionsRepository.UpdateSubscription(ctx, sub)
	}

	return s.subscriptionsRepository.CreateSubscription(ctx, sub)
}
