package users_transport_tg

import (
	"context"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	core_logger "github.com/tsvetkovdm/go-vpnbot/internal/core/logger"
	core_tg_response "github.com/tsvetkovdm/go-vpnbot/internal/core/transport/tg/response"
	"go.uber.org/zap"
)

func (h *UsersTGHandler) Fallback(
	ctx context.Context,
	update tgbotapi.Update,
) {
	log := core_logger.FromContext(ctx)

	log.Debug("invoke Fallback handler")

	if update.CallbackQuery != nil {
		h.fallbackCallback(ctx, update)
		return
	}

	h.removeReplyKeyboard(ctx, update)
	h.Start(ctx, update)
}

func (h *UsersTGHandler) fallbackCallback(
	ctx context.Context,
	update tgbotapi.Update,
) {
	log := core_logger.FromContext(ctx)
	responseHandler := core_tg_response.NewTGResponseHandler(log, update, h.bot)

	if update.CallbackQuery.Message == nil {
		return
	}

	overview, err := h.upsertOverview(ctx, update)
	if err != nil {
		refreshMarkup := tgbotapi.NewInlineKeyboardMarkup(refreshRow())
		responseHandler.EditErrorResponse(
			update.CallbackQuery.Message.MessageID,
			err,
			"failed to open home",
			&refreshMarkup,
		)
		return
	}

	text, markup := assembleHome(overview, time.Now())
	responseHandler.EditResponse(text, &markup)
}

func (h *UsersTGHandler) removeReplyKeyboard(
	ctx context.Context,
	update tgbotapi.Update,
) {
	log := core_logger.FromContext(ctx)
	chatID := update.Message.Chat.ID

	msg := tgbotapi.NewMessage(chatID, "⌨️")
	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(false)
	msg.DisableNotification = true

	sent, err := h.bot.Send(msg)
	if err != nil {
		log.Warn("fallback: send reply keyboard removal", zap.Error(err))
		return
	}

	if _, err := h.bot.Request(tgbotapi.NewDeleteMessage(chatID, sent.MessageID)); err != nil {
		log.Debug("fallback: delete reply keyboard removal", zap.Error(err))
	}
}
