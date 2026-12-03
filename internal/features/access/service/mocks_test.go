package access_service

import (
	"context"
	"fmt"

	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
	core_xray "github.com/tsvetkovdm/go-vpnbot/internal/core/xray"
)

// Ручной мок AccessRepository
// Возвращает заранее заданные данные
// Методы, которые Reconcile не вызывает, паникуют
type fakeAccessRepository struct {
	tags       []string
	tagsErr    error
	entries    []domain.AccessEntry
	entriesErr error
}

func (r *fakeAccessRepository) ListInboundTags(context.Context) ([]string, error) {
	return r.tags, r.tagsErr
}

func (r *fakeAccessRepository) ListDesiredAccess(context.Context) ([]domain.AccessEntry, error) {
	return r.entries, r.entriesErr
}

func (r *fakeAccessRepository) GetFeedOwnerByToken(context.Context, string) (domain.FeedOwner, error) {
	panic("unexpected call: GetFeedOwnerByToken")
}

func (r *fakeAccessRepository) EnsureFeedToken(context.Context, int64, string) (string, error) {
	panic("unexpected call: EnsureFeedToken")
}

func (r *fakeAccessRepository) ListAccessibleConnections(context.Context, int64) ([]domain.Connection, error) {
	panic("unexpected call: ListAccessibleConnections")
}

// Ручной мок XrayClient
// users и listErr - что "лежит" в xray по тегам
// addErr/removeErr - ошибка для конкретного email
// Каждый изменяющий вызов записывается в calls строкой
type fakeXrayClient struct {
	users     map[string][]core_xray.User
	listErr   map[string]error
	addErr    map[string]error
	removeErr map[string]error

	calls []string
}

func (c *fakeXrayClient) ListUsers(_ context.Context, tag string) ([]core_xray.User, error) {
	if err := c.listErr[tag]; err != nil {
		return nil, err
	}
	return c.users[tag], nil
}

func (c *fakeXrayClient) AddUser(_ context.Context, tag string, user core_xray.User) error {
	c.calls = append(c.calls, fmt.Sprintf("add %s %s %s", tag, user.Email, user.ID))
	return c.addErr[user.Email]
}

func (c *fakeXrayClient) RemoveUser(_ context.Context, tag string, email string) error {
	c.calls = append(c.calls, fmt.Sprintf("remove %s %s", tag, email))
	return c.removeErr[email]
}
