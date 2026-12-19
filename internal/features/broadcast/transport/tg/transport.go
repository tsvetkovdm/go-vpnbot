package broadcast_transport_tg

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	core_tg_dialog "github.com/tsvetkovdm/go-vpnbot/internal/core/transport/tg/dialog"
	core_tg_middleware "github.com/tsvetkovdm/go-vpnbot/internal/core/transport/tg/middleware"
	core_tg_poller "github.com/tsvetkovdm/go-vpnbot/internal/core/transport/tg/poller"
)

type BroadcastTGHandler struct {
	bot            *tgbotapi.BotAPI
	superAdminOnly core_tg_middleware.Middleware
	dialogStore    *core_tg_dialog.Store
	broadcastFlow  core_tg_dialog.Flow
}

type UsersService interface {
	ListTelegramIDs(ctx context.Context) ([]int64, error)
}

type Broadcaster interface {
	Enqueue(text string) bool
}

func NewBroadcastTGHandler(
	bot *tgbotapi.BotAPI,
	usersService UsersService,
	broadcaster Broadcaster,
	superAdminOnly core_tg_middleware.Middleware,
	dialogStore *core_tg_dialog.Store,
) *BroadcastTGHandler {
	return &BroadcastTGHandler{
		bot:            bot,
		superAdminOnly: superAdminOnly,
		dialogStore:    dialogStore,
		broadcastFlow:  newBroadcastFlow(usersService, broadcaster),
	}
}

func (h *BroadcastTGHandler) Routes() []core_tg_poller.Route {
	return []core_tg_poller.Route{
		core_tg_poller.NewRoute(
			"broadcast:start",
			core_tg_poller.TriggerCallbackPrefix,
			h.MenuBroadcast,
			h.superAdminOnly,
		),
	}
}

func (h *BroadcastTGHandler) Flows() []core_tg_dialog.Flow {
	return []core_tg_dialog.Flow{h.broadcastFlow}
}
