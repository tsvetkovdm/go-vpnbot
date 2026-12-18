package subscriptions_transport_worker

import (
	"context"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
	core_logger "github.com/tsvetkovdm/go-vpnbot/internal/core/logger"
	"go.uber.org/zap"
)

const remindInterval = 5 * time.Minute

type RemindWorker struct {
	subscriptionsService SubscriptionsService
	screens              Screens
	log                  *core_logger.Logger
}

type SubscriptionsService interface {
	ClaimDueReminders(
		ctx context.Context,
		now time.Time,
	) ([]domain.DueReminder, error)
}

type Screens interface {
	Replace(
		ctx context.Context,
		chatID int64,
		text string,
		markup tgbotapi.InlineKeyboardMarkup,
	) int
}

func NewRemindWorker(
	subscriptionsService SubscriptionsService,
	screens Screens,
	log *core_logger.Logger,
) *RemindWorker {
	return &RemindWorker{
		subscriptionsService: subscriptionsService,
		screens:              screens,
		log:                  log,
	}
}

func (w *RemindWorker) Run(ctx context.Context) error {
	w.log.Warn("start reminder worker", zap.Duration("interval", remindInterval))

	ticker := time.NewTicker(remindInterval)
	defer ticker.Stop()

	ctx = core_logger.ToContext(ctx, w.log)
	w.remind(ctx)
	for {
		select {
		case <-ctx.Done():
			w.log.Warn("reminder worker stopped")
			return nil
		case <-ticker.C:
			w.remind(ctx)
		}
	}
}

func (w *RemindWorker) remind(ctx context.Context) {
	reminders, err := w.subscriptionsService.ClaimDueReminders(ctx, time.Now())
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		w.log.Error("claim due reminders", zap.Error(err))
		return
	}

	for _, r := range reminders {
		w.send(ctx, r)
	}
}

func (w *RemindWorker) send(ctx context.Context, r domain.DueReminder) {
	fields := []zap.Field{
		zap.Int64("telegram_id", r.TelegramID),
		zap.String("kind", string(r.Kind)),
	}

	text, ok := reminderText(r)
	if !ok {
		w.log.Error("unknown reminder kind", fields...)
		return
	}

	if messageID := w.screens.Replace(ctx, r.TelegramID, text, reminderMarkup()); messageID == 0 {
		w.log.Warn("reminder not delivered", fields...)
		return
	}

	w.log.Info("reminder sent", fields...)
}
