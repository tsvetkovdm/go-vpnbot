package subscriptions_transport_worker

import (
	"fmt"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
)

const (
	threeDaysText = "⏳ Скоро закончится доступ к VPN\n\n" +
		"Доступ действует до %s включительно."

	lastDayText = "⚠️ Сегодня последний день доступа к VPN\n\n" +
		"Доступ действует до %s включительно."
)

func reminderText(r domain.DueReminder) (string, bool) {
	paidUntil := r.Subscription.PaidUntil(time.Local).Format("02.01")

	switch r.Kind {
	case domain.ReminderKindThreeDays:
		return fmt.Sprintf(threeDaysText, paidUntil), true
	case domain.ReminderKindLastDay:
		return fmt.Sprintf(lastDayText, paidUntil), true
	default:
		return "", false
	}
}

func reminderMarkup() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("💳 Тарифы", "plans:public"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("👤 Личный кабинет", "users:home"),
		),
	)
}
