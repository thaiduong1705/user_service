package user

import (
	"user_service/internal/domain"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"context"
)

// GetUserByUsername returns the user with the given username.
func (r *repository) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, dbutil.Translate(err, nil)
	}
	return &user, nil
}
