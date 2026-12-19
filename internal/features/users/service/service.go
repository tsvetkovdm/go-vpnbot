package users_service

import (
	"context"

	domain "github.com/tsvetkovdm/go-vpnbot/internal/core/domains"
)

type UsersService struct {
	usersRepository UsersRepository
	accessSyncer    AccessSyncer
}

type UsersRepository interface {
	UpsertUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	GetUserByTelegramID(
		ctx context.Context,
		telegramID int64,
	) (domain.User, error)

	BlockUser(
		ctx context.Context,
		telegramID int64,
	) error

	UnblockUser(
		ctx context.Context,
		telegramID int64,
	) error

	DeleteUser(
		ctx context.Context,
		telegramID int64,
	) error

	ListTelegramIDs(
		ctx context.Context,
	) ([]int64, error)

	ListUserOverviews(
		ctx context.Context,
		filter domain.UserFilter,
		limit, offset int,
	) ([]domain.UserOverview, int, error)

	GetUserOverview(
		ctx context.Context,
		userID int64,
	) (domain.UserOverview, error)

	GetUserOverviewByTelegramID(
		ctx context.Context,
		telegramID int64,
	) (domain.UserOverview, error)

	GetUserOverviewByUsername(
		ctx context.Context,
		username string,
	) (domain.UserOverview, error)
}

type AccessSyncer interface {
	Trigger()
}

func NewUsersService(
	usersRepository UsersRepository,
	accessSyncer AccessSyncer,
) *UsersService {
	return &UsersService{
		usersRepository: usersRepository,
		accessSyncer:    accessSyncer,
	}
}
