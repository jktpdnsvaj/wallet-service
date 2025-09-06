package usecase

import (
	"context"
	"errors"
	"github.com/oleghehe/wallet_service/internal/usecase/mocks"
	"testing"

	"github.com/oleghehe/wallet_service/internal/entity"
	"github.com/stretchr/testify/assert"
)

func TestUseCase_GetBalance_Success(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	uuid := "test-uuid-123"
	expectedBalance := 150.75

	mockRepo.On("GetBalanceByUUID", ctx, uuid).Return(expectedBalance, nil)

	balance, err := useCase.GetBalance(ctx, uuid)

	assert.NoError(t, err)
	assert.Equal(t, expectedBalance, balance)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_GetBalance_WalletNotFound(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	uuid := "non-existent-uuid"

	mockRepo.On("GetBalanceByUUID", ctx, uuid).Return(0.0, entity.WalletNotFound)

	balance, err := useCase.GetBalance(ctx, uuid)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, entity.WalletNotFound))
	assert.Equal(t, 0.0, balance)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_GetBalance_DBError(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	uuid := "test-uuid"
	dbError := errors.New("connection timeout")

	mockRepo.On("GetBalanceByUUID", ctx, uuid).Return(0.0, dbError)

	balance, err := useCase.GetBalance(ctx, uuid)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, entity.DBError))
	assert.Equal(t, 0.0, balance)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_GetBalance_ZeroBalance(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	uuid := "test-uuid-zero"
	expectedBalance := 0.0

	mockRepo.On("GetBalanceByUUID", ctx, uuid).Return(expectedBalance, nil)

	balance, err := useCase.GetBalance(ctx, uuid)

	assert.NoError(t, err)
	assert.Equal(t, expectedBalance, balance)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_GetBalance_NegativeBalance(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	uuid := "test-uuid-negative"
	expectedBalance := -50.25

	mockRepo.On("GetBalanceByUUID", ctx, uuid).Return(expectedBalance, nil)

	balance, err := useCase.GetBalance(ctx, uuid)

	assert.NoError(t, err)
	assert.Equal(t, expectedBalance, balance)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_GetBalance_LargeBalance(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	uuid := "test-uuid-large"
	expectedBalance := 999999.99

	mockRepo.On("GetBalanceByUUID", ctx, uuid).Return(expectedBalance, nil)

	balance, err := useCase.GetBalance(ctx, uuid)

	assert.NoError(t, err)
	assert.Equal(t, expectedBalance, balance)
	mockRepo.AssertExpectations(t)
}
