package users_service

import (
	"context"
	"fmt"
)

func (s *UsersService) ListTelegramIDs(
	ctx context.Context,
) ([]int64, error) {
	ids, err := s.usersRepository.ListTelegramIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list telegram ids: %w", err)
	}

	return ids, nil
}
