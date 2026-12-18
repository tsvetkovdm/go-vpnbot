package core_tg_poller

import (
	"context"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Router struct {
	commandRoutes  map[string]Route
	callbackRoutes []Route
	fallback       *Route
}

func NewRouter() *Router {
	return &Router{
		commandRoutes: make(map[string]Route),
	}
}

func (r *Router) RegisterRoutes(routes ...Route) {
	for _, route := range routes {
		switch route.Kind {
		case TriggerCommand:
			r.commandRoutes[route.Trigger] = route
		case TriggerCallbackPrefix:
			r.callbackRoutes = append(r.callbackRoutes, route)
		}
	}
}

func (r *Router) SetFallback(route Route) {
	r.fallback = &route
}

func (r *Router) Dispatch(ctx context.Context, update tgbotapi.Update) {
	route, ok := r.match(update)
	if !ok {
		if r.fallback == nil {
			return
		}
		route = *r.fallback
	}

	r.invoke(ctx, update, route)
}

func (r *Router) match(update tgbotapi.Update) (Route, bool) {
	switch {
	case update.Message != nil:
		route, ok := r.commandRoutes[update.Message.Command()]
		return route, ok
	case update.CallbackQuery != nil:
		for i := range r.callbackRoutes {
			if strings.HasPrefix(update.CallbackQuery.Data, r.callbackRoutes[i].Trigger) {
				return r.callbackRoutes[i], true
			}
		}
	}

	return Route{}, false
}

func (r *Router) invoke(ctx context.Context, update tgbotapi.Update, route Route) {
	handler := route.WithMiddleware()
	handler(ctx, update)
}
