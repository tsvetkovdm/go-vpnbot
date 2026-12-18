package users_transport_tg

import (
	"context"
	"fmt"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
	core_logger "github.com/tsvetkovdm/go-vpnbot/internal/core/logger"
	core_tg_request "github.com/tsvetkovdm/go-vpnbot/internal/core/transport/tg/request"
	core_tg_response "github.com/tsvetkovdm/go-vpnbot/internal/core/transport/tg/response"
)

func (h *UsersTGHandler) Start(
	ctx context.Context,
	update tgbotapi.Update,
) {
	log := core_logger.FromContext(ctx)
	responseHandler := core_tg_response.NewTGResponseHandler(log, update, h.bot)

	log.Debug("invoke Start handler")

	overview, err := h.upsertOverview(ctx, update)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to open home")
		return
	}

	text, markup := assembleHome(overview, time.Now())
	h.screens.Show(ctx, update, text, markup)
}

func (h *UsersTGHandler) upsertOverview(
	ctx context.Context,
	update tgbotapi.Update,
) (domain.UserOverview, error) {
	userTG := core_tg_request.FromUser(update)

	var username *string
	if userTG.UserName != "" {
		username = &userTG.UserName
	}

	user, err := h.usersService.UpsertUser(ctx, domain.NewUser(userTG.ID, username, userTG.FirstName))
	if err != nil {
		return domain.UserOverview{}, fmt.Errorf("upsert user: %w", err)
	}

	overview, err := h.usersService.GetUserOverview(ctx, user.ID)
	if err != nil {
		return domain.UserOverview{}, fmt.Errorf("get user overview: %w", err)
	}

	return overview, nil
}
