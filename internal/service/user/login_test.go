package user

import (
	commonjwt "github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"user_service/internal/domain"
	repo_mocks "user_service/internal/repository/mocks"
	jwt_mocks "github.com/thaiduong1705/common_pkgs/jwt/mocks"
	utils_mocks "github.com/thaiduong1705/common_pkgs/utils/mocks"
	"context"
	"errors"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var findUserError = errors.New("find user error")
var generateTokenError = errors.New("generate token error")

func TestService_Login(t *testing.T) {
	t.Parallel()

	foundUser := &domain.User{
		ID:       "1",
		Username: "username",
		Password: "hashed_password",
	}

	validClaims := func(claims jwt.MapClaims) bool {
		iat, iatOk := claims["iat"].(int64)
		exp, expOk := claims["exp"].(int64)
		return claims["sub"] == foundUser.ID && iatOk && expOk && exp-iat == int64(commonjwt.AccessTokenExpiration.Seconds())
	}

	// setupFoundUser returns a repository that finds foundUser.
	setupFoundUser := func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository {
		mockRepo := repo_mocks.NewUserRepository(t)
		mockRepo.On("GetUserByUsername", ctx, "username").Return(foundUser, nil)
		return mockRepo
	}

	testcases := []struct {
		name          string
		username      string
		password      string
		setupMockRepo func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository
		setupPassMock func(t *testing.T, ctx context.Context) *utils_mocks.PasswordUtil
		setupJwtMock  func(t *testing.T) *jwt_mocks.Generator
		expectedToken string
		expectedErr   error
	}{
		{
			name:          "success",
			username:      "username",
			password:      "password",
			setupMockRepo: setupFoundUser,
			setupPassMock: func(t *testing.T, ctx context.Context) *utils_mocks.PasswordUtil {
				mockPass := utils_mocks.NewPasswordUtil(t)
				mockPass.On("Verify", "password", "hashed_password").Return(true)
				return mockPass
			},
			setupJwtMock: func(t *testing.T) *jwt_mocks.Generator {
				mockJwt := jwt_mocks.NewGenerator(t)
				mockJwt.On("Generate", mock.MatchedBy(validClaims)).Return("access_token", nil)
				return mockJwt
			},
			expectedToken: "access_token",
		},
		{
			name:     "user not found",
			username: "username",
			password: "password",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository {
				mockRepo := repo_mocks.NewUserRepository(t)
				mockRepo.On("GetUserByUsername", ctx, "username").Return(nil, dbutil.ErrNotFound)
				return mockRepo
			},
			setupPassMock: func(t *testing.T, ctx context.Context) *utils_mocks.PasswordUtil {
				return utils_mocks.NewPasswordUtil(t)
			},
			setupJwtMock: func(t *testing.T) *jwt_mocks.Generator {
				return jwt_mocks.NewGenerator(t)
			},
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name:     "find user got error",
			username: "username",
			password: "password",
			setupMockRepo: func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository {
				mockRepo := repo_mocks.NewUserRepository(t)
				mockRepo.On("GetUserByUsername", ctx, "username").Return(nil, findUserError)
				return mockRepo
			},
			setupPassMock: func(t *testing.T, ctx context.Context) *utils_mocks.PasswordUtil {
				return utils_mocks.NewPasswordUtil(t)
			},
			setupJwtMock: func(t *testing.T) *jwt_mocks.Generator {
				return jwt_mocks.NewGenerator(t)
			},
			expectedErr: findUserError,
		},
		{
			name:          "wrong password",
			username:      "username",
			password:      "wrong_password",
			setupMockRepo: setupFoundUser,
			setupPassMock: func(t *testing.T, ctx context.Context) *utils_mocks.PasswordUtil {
				mockPass := utils_mocks.NewPasswordUtil(t)
				mockPass.On("Verify", "wrong_password", "hashed_password").Return(false)
				return mockPass
			},
			setupJwtMock: func(t *testing.T) *jwt_mocks.Generator {
				return jwt_mocks.NewGenerator(t)
			},
			expectedErr: domain.ErrWrongPassword,
		},
		{
			name:          "generate token got error",
			username:      "username",
			password:      "password",
			setupMockRepo: setupFoundUser,
			setupPassMock: func(t *testing.T, ctx context.Context) *utils_mocks.PasswordUtil {
				mockPass := utils_mocks.NewPasswordUtil(t)
				mockPass.On("Verify", "password", "hashed_password").Return(true)
				return mockPass
			},
			setupJwtMock: func(t *testing.T) *jwt_mocks.Generator {
				mockJwt := jwt_mocks.NewGenerator(t)
				mockJwt.On("Generate", mock.MatchedBy(validClaims)).Return("", generateTokenError)
				return mockJwt
			},
			expectedErr: generateTokenError,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			mockRepo := tc.setupMockRepo(t, ctx)
			mockPass := tc.setupPassMock(t, ctx)
			mockJwt := tc.setupJwtMock(t)

			svc := NewService(mockRepo, mockPass, mockJwt)

			token, err := svc.Login(ctx, tc.username, tc.password)
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Empty(t, token)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.expectedToken, token)
		})
	}
}
