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

var updateUserError = errors.New("update user error")

func TestService_UpdateMyInfo(t *testing.T) {
	t.Parallel()

	inputUser := &domain.User{
		ID:          "1",
		Email:       "new@gmail.com",
		DisplayName: "New Name",
	}

	// setupRepo returns a repository whose UpdateUserById returns err.
	setupRepo := func(err error) func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository {
		return func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository {
			mockRepo := repo_mocks.NewUserRepository(t)
			mockRepo.On("UpdateUserById", ctx, inputUser).Return(err)
			return mockRepo
		}
	}

	testcases := []struct {
		name          string
		setupRepoMock func(t *testing.T, ctx context.Context) *repo_mocks.UserRepository
		expectedErr   error
	}{
		{
			name:          "success",
			setupRepoMock: setupRepo(nil),
		},
		{
			name:          "user not found",
			setupRepoMock: setupRepo(dbutil.ErrNotFound),
			expectedErr:   dbutil.ErrNotFound,
		},
		{
			name:          "duplicated field",
			setupRepoMock: setupRepo(&dbutil.DuplicateError{Field: "Email"}),
			expectedErr:   dbutil.ErrAlreadyExists,
		},
		{
			name:          "update user got error",
			setupRepoMock: setupRepo(updateUserError),
			expectedErr:   updateUserError,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockRepo := tc.setupRepoMock(t, t.Context())
			mockPass := utils_mocks.NewPasswordUtil(t)
			mockJwt := jwt_mocks.NewGenerator(t)
			svc := NewService(mockRepo, mockPass, mockJwt)

			err := svc.UpdateMyInfo(t.Context(), inputUser)

			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}
