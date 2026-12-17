package access_service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
	core_xray "github.com/tsvetkovdm/go-vpnbot/internal/core/xray"
)

// UUID в нижнем регистре, как отдаёт uuid.UUID.String()
const (
	uuidA = "11111111-1111-1111-1111-111111111111"
	uuidB = "22222222-2222-2222-2222-222222222222"
	uuidC = "33333333-3333-3333-3333-333333333333"
)

func TestDiffInbound(t *testing.T) {
	testCases := []struct {
		name         string
		desired      map[string]string // email -> uuid
		actual       []core_xray.User
		wantAdd      []core_xray.User
		wantToRemove []string
	}{
		{
			name: "пусто и там, и там",
		},
		{
			name:    "новый пользователь - добавить",
			desired: map[string]string{"user-a": uuidA},
			wantAdd: []core_xray.User{{Email: "user-a", ID: uuidA}},
		},
		{
			name:         "доступа больше нет - удалить",
			actual:       []core_xray.User{{Email: "user-a", ID: uuidA}},
			wantToRemove: []string{"user-a"},
		},
		{
			name:    "уже в синхроне - ничего",
			desired: map[string]string{"user-a": uuidA},
			actual:  []core_xray.User{{Email: "user-a", ID: uuidA}},
		},
		{
			name:         "сменился UUID - удалить и добавить заново",
			desired:      map[string]string{"user-a": uuidB},
			actual:       []core_xray.User{{Email: "user-a", ID: uuidA}},
			wantAdd:      []core_xray.User{{Email: "user-a", ID: uuidB}},
			wantToRemove: []string{"user-a"},
		},
		{
			name:    "UUID отличается только регистром - это тот же UUID",
			desired: map[string]string{"user-a": "aaaaaaaa-0000-0000-0000-000000000000"},
			actual:  []core_xray.User{{Email: "user-a", ID: "AAAAAAAA-0000-0000-0000-000000000000"}},
		},
		{
			name: "ручные клиенты из config.json не трогаются",
			actual: []core_xray.User{
				{Email: "me", ID: uuidA},
				{Email: "ilya", ID: uuidB},
			},
		},
		{
			name:    "ручной клиент с тем же UUID не мешает добавить бот-пользователя",
			desired: map[string]string{"user-a": uuidA},
			actual:  []core_xray.User{{Email: "me", ID: uuidA}},
			wantAdd: []core_xray.User{{Email: "user-a", ID: uuidA}},
		},
		{
			name: "результат отсортирован по email",
			desired: map[string]string{
				"user-c": uuidC,
				"user-a": uuidA,
				"user-b": uuidB,
			},
			actual: []core_xray.User{
				{Email: "user-z", ID: uuidA},
				{Email: "user-y", ID: uuidB},
			},
			wantAdd: []core_xray.User{
				{Email: "user-a", ID: uuidA},
				{Email: "user-b", ID: uuidB},
				{Email: "user-c", ID: uuidC},
			},
			wantToRemove: []string{"user-y", "user-z"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotAdd, gotRemove := diffInbound(tc.desired, tc.actual)

			// slices.Equal считает nil и пустой срез равными
			if !slices.Equal(gotAdd, tc.wantAdd) {
				t.Errorf("toAdd = %v, want %v", gotAdd, tc.wantAdd)
			}
			if !slices.Equal(gotRemove, tc.wantToRemove) {
				t.Errorf("toRemove = %v, want %v", gotRemove, tc.wantToRemove)
			}
		})
	}
}

var errXray = errors.New("xray is down")

func TestReconcile(t *testing.T) {
	testCases := []struct {
		name    string
		dryRun  bool
		tags    []string
		entries []domain.AccessEntry
		xray    *fakeXrayClient

		wantCalls   []string
		wantAdded   []domain.XraySyncChange
		wantRemoved []domain.XraySyncChange
		wantErrors  int
	}{
		{
			name: "сначала удаляет, потом добавляет",
			tags: []string{"nl"},
			entries: []domain.AccessEntry{
				entry("nl", "user-new", uuidA),
				entry("nl", "user-moved", uuidC),
			},
			xray: &fakeXrayClient{users: map[string][]core_xray.User{
				"nl": {
					{Email: "user-old", ID: uuidB},
					{Email: "user-moved", ID: uuidB}, // сменился UUID
					{Email: "me", ID: uuidC},         // ручной
				},
			}},
			wantCalls: []string{
				"remove nl user-moved",
				"remove nl user-old",
				"add nl user-moved " + uuidC,
				"add nl user-new " + uuidA,
			},
			wantAdded:   changes("nl", "user-moved", "user-new"),
			wantRemoved: changes("nl", "user-moved", "user-old"),
		},
		{
			name:   "dry-run: отчёт тот же, но xray не трогаем",
			dryRun: true,
			tags:   []string{"nl"},
			entries: []domain.AccessEntry{
				entry("nl", "user-new", uuidA),
			},
			xray: &fakeXrayClient{users: map[string][]core_xray.User{
				"nl": {{Email: "user-old", ID: uuidB}},
			}},
			wantCalls:   nil,
			wantAdded:   changes("nl", "user-new"),
			wantRemoved: changes("nl", "user-old"),
		},
		{
			name: "ошибка ListUsers по одному тегу не ломает остальные",
			tags: []string{"broken", "nl"},
			entries: []domain.AccessEntry{
				entry("broken", "user-a", uuidA),
				entry("nl", "user-a", uuidA),
			},
			xray: &fakeXrayClient{
				listErr: map[string]error{"broken": errXray},
			},
			wantCalls:  []string{"add nl user-a " + uuidA},
			wantAdded:  changes("nl", "user-a"),
			wantErrors: 1,
		},
		{
			name: "ошибка AddUser: в отчёте ошибка, остальные добавляются",
			tags: []string{"nl"},
			entries: []domain.AccessEntry{
				entry("nl", "user-a", uuidA),
				entry("nl", "user-b", uuidB),
			},
			xray: &fakeXrayClient{
				addErr: map[string]error{"user-a": errXray},
			},
			wantCalls: []string{
				"add nl user-a " + uuidA,
				"add nl user-b " + uuidB,
			},
			wantAdded:  changes("nl", "user-b"),
			wantErrors: 1,
		},
		{
			name: "ошибка RemoveUser: в отчёте ошибка, остальные удаляются",
			tags: []string{"nl"},
			xray: &fakeXrayClient{
				users: map[string][]core_xray.User{"nl": {
					{Email: "user-a", ID: uuidA},
					{Email: "user-b", ID: uuidB},
				}},
				removeErr: map[string]error{"user-a": errXray},
			},
			wantCalls: []string{
				"remove nl user-a",
				"remove nl user-b",
			},
			wantRemoved: changes("nl", "user-b"),
			wantErrors:  1,
		},
		{
			name: "тег без желаемых пользователей (подключение выключено) - вычистить",
			tags: []string{"off"},
			xray: &fakeXrayClient{users: map[string][]core_xray.User{
				"off": {
					{Email: "user-a", ID: uuidA},
					{Email: "me", ID: uuidB},
				},
			}},
			wantCalls:   []string{"remove off user-a"},
			wantRemoved: changes("off", "user-a"),
		},
		{
			name: "всё в синхроне - пустой отчёт",
			tags: []string{"nl"},
			entries: []domain.AccessEntry{
				entry("nl", "user-a", uuidA),
			},
			xray: &fakeXrayClient{users: map[string][]core_xray.User{
				"nl": {{Email: "user-a", ID: uuidA}},
			}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeAccessRepository{tags: tc.tags, entries: tc.entries}
			s := NewAccessService(repo, tc.xray)

			report, err := s.Reconcile(context.Background(), tc.dryRun)
			if err != nil {
				t.Fatalf("Reconcile() error = %v, want nil", err)
			}

			if report.DryRun != tc.dryRun {
				t.Errorf("report.DryRun = %v, want %v", report.DryRun, tc.dryRun)
			}
			if !slices.Equal(tc.xray.calls, tc.wantCalls) {
				t.Errorf("xray calls = %q, want %q", tc.xray.calls, tc.wantCalls)
			}
			if !slices.Equal(report.Added, tc.wantAdded) {
				t.Errorf("report.Added = %v, want %v", report.Added, tc.wantAdded)
			}
			if !slices.Equal(report.Removed, tc.wantRemoved) {
				t.Errorf("report.Removed = %v, want %v", report.Removed, tc.wantRemoved)
			}
			if len(report.Errors) != tc.wantErrors {
				t.Fatalf("len(report.Errors) = %d, want %d (%v)", len(report.Errors), tc.wantErrors, report.Errors)
			}
			for _, e := range report.Errors {
				if !errors.Is(e, errXray) {
					t.Errorf("report error = %v, want errXray", e)
				}
			}
		})
	}
}

// Сбой БД - единственный случай, когда Reconcile возвращает ошибку:
// без источника правды xray трогать нельзя
func TestReconcile_DatabaseError(t *testing.T) {
	errDB := errors.New("db is down")

	testCases := []struct {
		name string
		repo *fakeAccessRepository
	}{
		{
			name: "ListInboundTags",
			repo: &fakeAccessRepository{tagsErr: errDB},
		},
		{
			name: "ListDesiredAccess",
			repo: &fakeAccessRepository{tags: []string{"nl"}, entriesErr: errDB},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			xray := &fakeXrayClient{users: map[string][]core_xray.User{
				"nl": {{Email: "user-a", ID: uuidA}},
			}}
			s := NewAccessService(tc.repo, xray)

			_, err := s.Reconcile(context.Background(), false)
			if !errors.Is(err, errDB) {
				t.Fatalf("Reconcile() error = %v, want errDB", err)
			}
			if len(xray.calls) != 0 {
				t.Errorf("xray calls = %q, want none", xray.calls)
			}
		})
	}
}

func entry(tag, email, id string) domain.AccessEntry {
	return domain.AccessEntry{
		InboundTag: tag,
		Email:      email,
		XrayUUID:   uuid.MustParse(id),
	}
}

func changes(tag string, emails ...string) []domain.XraySyncChange {
	result := make([]domain.XraySyncChange, 0, len(emails))
	for _, email := range emails {
		result = append(result, domain.XraySyncChange{InboundTag: tag, Email: email})
	}
	return result
}
