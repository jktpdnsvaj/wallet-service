package api

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/oleghehe/wallet_service/internal/api/mocks"

	"github.com/oleghehe/wallet_service/internal/entity"
	walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"
	"github.com/stretchr/testify/assert"
)

func TestServer_GetBalance_Success(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	params := walletV1.GetBalanceParams{
		WalletUUID: "test-uuid-123",
	}
	expectedBalance := 150.75

	mock.On("GetBalance", ctx, params.WalletUUID).Return(expectedBalance, nil)

	result, err := server.GetBalance(ctx, params)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	balanceResponse, ok := result.(*walletV1.GetBalanceResponse)
	assert.True(t, ok)
	assert.Equal(t, expectedBalance, balanceResponse.Balance)
	mock.AssertExpectations(t)
}

func TestServer_GetBalance_WalletNotFound(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	params := walletV1.GetBalanceParams{
		WalletUUID: "non-existent-uuid",
	}

	mock.On("GetBalance", ctx, params.WalletUUID).Return(0.0, entity.WalletNotFound)

	result, err := server.GetBalance(ctx, params)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, entity.WalletNotFound))
	assert.NotNil(t, result)

	badRequestError, ok := result.(*walletV1.NotFoundError)
	assert.True(t, ok)
	assert.Equal(t, http.StatusBadRequest, badRequestError.Code)
	assert.Equal(t, entity.WalletNotFound.Error(), badRequestError.Message)
	mock.AssertExpectations(t)
}

func TestServer_GetBalance_DBError(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	params := walletV1.GetBalanceParams{
		WalletUUID: "test-uuid",
	}
	dbError := errors.New("database connection error")

	mock.On("GetBalance", ctx, params.WalletUUID).Return(0.0, dbError)

	result, err := server.GetBalance(ctx, params)

	assert.Error(t, err)
	assert.NotNil(t, result)

	internalServerError, ok := result.(*walletV1.InternalServerError)
	assert.True(t, ok)
	assert.Equal(t, http.StatusInternalServerError, internalServerError.Code)
	assert.Equal(t, dbError.Error(), internalServerError.Message)
	mock.AssertExpectations(t)
}

func TestServer_GetBalance_ZeroBalance(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	params := walletV1.GetBalanceParams{
		WalletUUID: "test-uuid-zero",
	}
	expectedBalance := 0.0

	mock.On("GetBalance", ctx, params.WalletUUID).Return(expectedBalance, nil)

	result, err := server.GetBalance(ctx, params)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	balanceResponse, ok := result.(*walletV1.GetBalanceResponse)
	assert.True(t, ok)
	assert.Equal(t, expectedBalance, balanceResponse.Balance)
	mock.AssertExpectations(t)
}

func TestServer_GetBalance_NegativeBalance(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	params := walletV1.GetBalanceParams{
		WalletUUID: "test-uuid-negative",
	}
	expectedBalance := -50.25

	mock.On("GetBalance", ctx, params.WalletUUID).Return(expectedBalance, nil)

	result, err := server.GetBalance(ctx, params)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	balanceResponse, ok := result.(*walletV1.GetBalanceResponse)
	assert.True(t, ok)
	assert.Equal(t, expectedBalance, balanceResponse.Balance)
	mock.AssertExpectations(t)
}

func TestServer_GetBalance_LargeBalance(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	params := walletV1.GetBalanceParams{
		WalletUUID: "test-uuid-large",
	}
	expectedBalance := 999999.99

	mock.On("GetBalance", ctx, params.WalletUUID).Return(expectedBalance, nil)

	result, err := server.GetBalance(ctx, params)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	balanceResponse, ok := result.(*walletV1.GetBalanceResponse)
	assert.True(t, ok)
	assert.Equal(t, expectedBalance, balanceResponse.Balance)
	mock.AssertExpectations(t)
}
