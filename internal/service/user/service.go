package user

import (
	"user_service/internal/domain"
	userRepository "user_service/internal/repository/user"
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/utils"
	"context"
)

// Service contains the user business logic.
type Service interface {
	Register(ctx context.Context, user *domain.User) (*domain.User, error)
	Login(ctx context.Context, username, password string) (string, error)
	GetMyInfo(ctx context.Context, id string) (*domain.User, error)
	UpdateMyInfo(ctx context.Context, user *domain.User) error
}

type service struct {
	userRepo     userRepository.Repository
	passwordUtil utils.PasswordUtil
	jwtGen       jwt.Generator
}

// NewService creates a user Service.
func NewService(userRepo userRepository.Repository, passwordUtil utils.PasswordUtil, jwtGen jwt.Generator) Service {
	return &service{
		userRepo:     userRepo,
		passwordUtil: passwordUtil,
		jwtGen:       jwtGen,
	}
}
