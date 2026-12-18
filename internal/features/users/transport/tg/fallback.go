package users_transport_tg

import (
	"context"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	core_logger "github.com/tsvetkovdm/go-vpnbot/internal/core/logger"
	core_tg_response "github.com/tsvetkovdm/go-vpnbot/internal/core/transport/tg/response"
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
