package broadcast_transport_worker

import (
	"context"
	"fmt"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	core_logger "github.com/tsvetkovdm/go-vpnbot/internal/core/logger"
	"go.uber.org/zap"
)

const (
	broadcastPause = 40 * time.Millisecond
	maxFailedShown = 20
)

type BroadcastWorker struct {
	usersService UsersService
	sender       Sender
	screens      Screens
	log          *core_logger.Logger
	jobs         chan job
}

type UsersService interface {
	ListTelegramIDs(ctx context.Context) ([]int64, error)
}

type Screens interface {
	Replace(
		ctx context.Context,
		chatID int64,
		text string,
		markup tgbotapi.InlineKeyboardMarkup,
	) int
}

type job struct {
	adminChatID int64
	text        string
}

func NewBroadcastWorker(
	usersService UsersService,
	sender Sender,
	screens Screens,
	log *core_logger.Logger,
) *BroadcastWorker {
	return &BroadcastWorker{
		usersService: usersService,
		sender:       sender,
		screens:      screens,
		log:          log,
		jobs:         make(chan job),
	}
}

func (w *BroadcastWorker) Enqueue(adminChatID int64, text string) bool {
	select {
	case w.jobs <- job{adminChatID: adminChatID, text: text}:
		return true
	default:
		return false
	}
}

func (w *BroadcastWorker) Run(ctx context.Context) error {
	w.log.Warn("start broadcast worker")

	ctx = core_logger.ToContext(ctx, w.log)
	for {
		select {
		case <-ctx.Done():
			w.log.Warn("broadcast worker stopped")
			return nil
		case j := <-w.jobs:
			w.run(ctx, j)
		}
	}
}

func (w *BroadcastWorker) run(ctx context.Context, j job) {
	ids, err := w.usersService.ListTelegramIDs(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		w.log.Error("broadcast: list telegram ids", zap.Error(err))
		w.screens.Replace(ctx, j.adminChatID, "❌ Рассылка не началась: не удалось получить список пользователей.", reportMarkup())
		return
	}

	w.log.Info("broadcast started", zap.Int("total", len(ids)))
	report := broadcast(ctx, w.sender, ids, j.text, broadcastPause)

	for _, f := range report.Failed {
		w.log.Warn("broadcast not delivered", zap.Int64("telegram_id", f.TelegramID), zap.Error(f.Err))
	}

	if report.Interrupted() {
		w.log.Warn("broadcast interrupted",
			zap.Int("delivered", report.Delivered),
			zap.Int("failed", len(report.Failed)),
			zap.Int("total", report.Total),
		)
		return
	}

	w.log.Info("broadcast finished",
		zap.Int("delivered", report.Delivered),
		zap.Int("total", report.Total),
	)
	w.screens.Replace(ctx, j.adminChatID, reportText(report), reportMarkup())
}

func reportText(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📢 Рассылка завершена\n\nДоставлено: %d из %d", r.Delivered, r.Total)

	if len(r.Failed) == 0 {
		return b.String()
	}

	b.WriteString("\n\nНе доставлено:")
	for i, f := range r.Failed {
		if i == maxFailedShown {
			fmt.Fprintf(&b, "\n…и ещё %d", len(r.Failed)-maxFailedShown)
			break
		}
		fmt.Fprintf(&b, "\n• %d — %v", f.TelegramID, f.Err)
	}

	return b.String()
}

func reportMarkup() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🛠 Админ-меню", "admins:menu"),
		),
	)
}
