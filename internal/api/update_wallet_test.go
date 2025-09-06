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

func TestServer_UpdateWallet_Success(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	req := &walletV1.UpdateWalletRequest{
		WalletUUID:    "test-uuid-123",
		OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
		Amount:        100.50,
	}
	expectedUUID := "test-uuid-123"

	expectedEntityReq := &entity.WalletRequest{
		WalletUUID: req.WalletUUID,
		Operation:  entity.OperationTypeDeposit,
		Amount:     req.Amount,
	}

	mock.On("UpdateWallet", ctx, expectedEntityReq).Return(expectedUUID, nil)

	result, err := server.UpdateWallet(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	updateResponse, ok := result.(*walletV1.UpdateWalletResponse)
	assert.True(t, ok)
	assert.Equal(t, expectedUUID, updateResponse.WalletUUID)
	mock.AssertExpectations(t)
}

func TestServer_UpdateWallet_Withdraw_Success(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	req := &walletV1.UpdateWalletRequest{
		WalletUUID:    "test-uuid-456",
		OperationType: walletV1.UpdateWalletRequestOperationTypeWITHDRAW,
		Amount:        50.25,
	}
	expectedUUID := "test-uuid-456"

	expectedEntityReq := &entity.WalletRequest{
		WalletUUID: req.WalletUUID,
		Operation:  entity.OperationTypeWithdraw,
		Amount:     req.Amount,
	}

	mock.On("UpdateWallet", ctx, expectedEntityReq).Return(expectedUUID, nil)

	result, err := server.UpdateWallet(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	updateResponse, ok := result.(*walletV1.UpdateWalletResponse)
	assert.True(t, ok)
	assert.Equal(t, expectedUUID, updateResponse.WalletUUID)
	mock.AssertExpectations(t)
}

func TestServer_UpdateWallet_WalletNotFound(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	req := &walletV1.UpdateWalletRequest{
		WalletUUID:    "non-existent-uuid",
		OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
		Amount:        100.0,
	}

	expectedEntityReq := &entity.WalletRequest{
		WalletUUID: req.WalletUUID,
		Operation:  entity.OperationTypeDeposit,
		Amount:     req.Amount,
	}

	mock.On("UpdateWallet", ctx, expectedEntityReq).Return("", entity.WalletNotFound)

	result, err := server.UpdateWallet(ctx, req)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, entity.WalletNotFound))
	assert.NotNil(t, result)

	badRequestErr, ok := result.(*walletV1.NotFoundError)
	assert.True(t, ok)
	assert.Equal(t, http.StatusBadRequest, badRequestErr.Code)
	assert.Equal(t, entity.WalletNotFound.Error(), badRequestErr.Message)
	mock.AssertExpectations(t)
}

func TestServer_UpdateWallet_CreateTransactionError(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	req := &walletV1.UpdateWalletRequest{
		WalletUUID:    "test-uuid",
		OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
		Amount:        100.0,
	}

	expectedEntityReq := &entity.WalletRequest{
		WalletUUID: req.WalletUUID,
		Operation:  entity.OperationTypeDeposit,
		Amount:     req.Amount,
	}

	mock.On("UpdateWallet", ctx, expectedEntityReq).Return("", entity.CreateTransactionError)

	result, err := server.UpdateWallet(ctx, req)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, entity.CreateTransactionError))
	assert.NotNil(t, result)

	internalServerError, ok := result.(*walletV1.InternalServerError)
	assert.True(t, ok)
	assert.Equal(t, http.StatusInternalServerError, internalServerError.Code)
	assert.Equal(t, entity.CreateTransactionError.Error(), internalServerError.Message)
	mock.AssertExpectations(t)
}

func TestServer_UpdateWallet_ZeroAmount(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	req := &walletV1.UpdateWalletRequest{
		WalletUUID:    "test-uuid-zero",
		OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
		Amount:        0.0,
	}
	expectedUUID := "test-uuid-zero"

	expectedEntityReq := &entity.WalletRequest{
		WalletUUID: req.WalletUUID,
		Operation:  entity.OperationTypeDeposit,
		Amount:     req.Amount,
	}

	mock.On("UpdateWallet", ctx, expectedEntityReq).Return(expectedUUID, nil)

	result, err := server.UpdateWallet(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	updateResponse, ok := result.(*walletV1.UpdateWalletResponse)
	assert.True(t, ok)
	assert.Equal(t, expectedUUID, updateResponse.WalletUUID)
	mock.AssertExpectations(t)
}

func TestServer_UpdateWallet_LargeAmount(t *testing.T) {
	mock := &mocks.MockUseCase{}
	server := NewServer(mock)

	ctx := context.Background()
	req := &walletV1.UpdateWalletRequest{
		WalletUUID:    "test-uuid-large",
		OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
		Amount:        999999.99,
	}
	expectedUUID := "test-uuid-large"

	expectedEntityReq := &entity.WalletRequest{
		WalletUUID: req.WalletUUID,
		Operation:  entity.OperationTypeDeposit,
		Amount:     req.Amount,
	}

	mock.On("UpdateWallet", ctx, expectedEntityReq).Return(expectedUUID, nil)

	result, err := server.UpdateWallet(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	updateResponse, ok := result.(*walletV1.UpdateWalletResponse)
	assert.True(t, ok)
	assert.Equal(t, expectedUUID, updateResponse.WalletUUID)
	mock.AssertExpectations(t)
}
