package broadcast_transport_tg

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	core_tg_dialog "github.com/tsvetkovdm/go-vpnbot/internal/core/transport/tg/dialog"
)

const (
	stepAwaitTextID core_tg_dialog.StepID = "broadcast.await_text"
	stepConfirmID   core_tg_dialog.StepID = "broadcast.confirm"

	sendValue = "broadcast_send"
	textKey   = "text"

	maxTextLen = 3500
)

func newBroadcastFlow(usersService UsersService, broadcaster Broadcaster) core_tg_dialog.Flow {
	exitMarkup := adminMenuMarkup()

	return core_tg_dialog.NewFlow(
		"broadcast",
		stepAwaitTextID,
		"Рассылка отменена.",
		&exitMarkup,
		stepAwaitText(usersService),
		stepConfirm(usersService, broadcaster),
	)
}

func stepAwaitText(usersService UsersService) core_tg_dialog.Step {
	return core_tg_dialog.Step{
		ID:    stepAwaitTextID,
		Enter: "📢 Пришлите текст рассылки:\n\n",
		OnInput: func(
			ctx context.Context,
			session *core_tg_dialog.Session,
			input string,
		) core_tg_dialog.Result {
			return preview(ctx, usersService, session, input)
		},
	}
}

func stepConfirm(usersService UsersService, broadcaster Broadcaster) core_tg_dialog.Step {
	markup := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✅ Отправить", core_tg_dialog.ButtonData(sendValue)),
		),
	)

	return core_tg_dialog.Step{
		ID:     stepConfirmID,
		Enter:  "Отправить рассылку?",
		Markup: &markup,
		OnInput: func(
			ctx context.Context,
			session *core_tg_dialog.Session,
			input string,
		) core_tg_dialog.Result {
			if input != sendValue {
				return preview(ctx, usersService, session, input)
			}

			text := session.Data[textKey]
			if text == "" {
				return core_tg_dialog.Result{
					Kind:    core_tg_dialog.Complete,
					Message: "Текст рассылки потерялся. Начните заново.",
				}
			}

			if !broadcaster.Enqueue(text) {
				return core_tg_dialog.Result{
					Kind:    core_tg_dialog.Complete,
					Message: "⏳ Предыдущая рассылка ещё идёт. Дождитесь итога и попробуйте снова.",
				}
			}

			return core_tg_dialog.Result{
				Kind:    core_tg_dialog.Complete,
				Message: "📢 Рассылка запущена. Итог придёт отдельным сообщением.",
			}
		},
	}
}

func preview(
	ctx context.Context,
	usersService UsersService,
	session *core_tg_dialog.Session,
	input string,
) core_tg_dialog.Result {
	text := strings.TrimSpace(input)
	if text == "" {
		return core_tg_dialog.Result{
			Kind:    core_tg_dialog.Retry,
			Message: "Пустой текст.",
		}
	}

	if n := utf8.RuneCountInString(text); n > maxTextLen {
		return core_tg_dialog.Result{
			Kind:    core_tg_dialog.Retry,
			Message: fmt.Sprintf("Слишком длинный текст: %d символов, максимум %d.", n, maxTextLen),
		}
	}

	ids, err := usersService.ListTelegramIDs(ctx)
	if err != nil {
		return core_tg_dialog.Result{
			Kind:   core_tg_dialog.Abort,
			Err:    err,
			LogMsg: "failed to count broadcast recipients",
		}
	}

	session.Data[textKey] = text

	return core_tg_dialog.Result{
		Kind:    core_tg_dialog.Advance,
		Next:    stepConfirmID,
		Message: previewText(len(ids), text),
	}
}

func previewText(recipients int, text string) string {
	return fmt.Sprintf(
		"📢 Предпросмотр рассылки. Получателей: %d\n\n— — —\n%s\n— — —\n\nЧтобы исправить, пришлите новый текст.",
		recipients,
		text,
	)
}

func adminMenuMarkup() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🛠 Админ-меню", "admins:menu"),
		),
	)
}
