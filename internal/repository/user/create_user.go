package user

import (
	"user_service/internal/domain"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"context"
)

// CreateUser inserts the user into the database, translating DB errors to domain errors
// (dbutil.ErrAlreadyExists, dbutil.ErrInvalidInput).
func (r *repository) CreateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, dbutil.Translate(err, uniqueConstraints)
	}
	return user, nil
}
