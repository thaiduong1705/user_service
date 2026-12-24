package user

import (
	"github.com/thaiduong1705/common_pkgs/dbutil"
	"user_service/internal/domain"
	repo_mocks "user_service/internal/repository/mocks"
	jwt_mocks "github.com/thaiduong1705/common_pkgs/jwt/mocks"
	utils_mocks "github.com/thaiduong1705/common_pkgs/utils/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

var getUserError = errors.New("get user error")

func TestService_GetMyInfo(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name          string
		id            string
		setupRepoMock func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository
		expectedErr   error
	}{
		{
			name: "success",
			id:   "1",
			setupRepoMock: func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository {
				mockRepo := repo_mocks.NewUserRepository(t)
				mockRepo.On("GetUserById", ctx, "1").Return(&domain.User{
					ID: "1",
				}, nil)
				return mockRepo
			},
		},
		{
			name: "user not found",
			id:   "1",
			setupRepoMock: func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository {
				mockRepo := repo_mocks.NewUserRepository(t)
				mockRepo.On("GetUserById", ctx, "1").Return(nil, dbutil.ErrNotFound)
				return mockRepo
			},
			expectedErr: dbutil.ErrNotFound,
		},
		{
			name: "get user got error",
			id:   "1",
			setupRepoMock: func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository {
				mockRepo := repo_mocks.NewUserRepository(t)
				mockRepo.On("GetUserById", ctx, "1").Return(nil, getUserError)
				return mockRepo
			},
			expectedErr: getUserError,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRepo := tc.setupRepoMock(t, t.Context())
			mockPass := utils_mocks.NewPasswordUtil(t)
			mockJwt := jwt_mocks.NewGenerator(t)
			svc := NewService(mockRepo, mockPass, mockJwt)
			user, err := svc.GetMyInfo(t.Context(), tc.id)

			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, user)
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, user)
			assert.Equal(t, user.ID, tc.id)
		})
	}
}
