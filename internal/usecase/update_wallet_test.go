package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/oleghehe/wallet_service/internal/usecase/mocks"

	"github.com/jackc/pgx/v5"
	"github.com/oleghehe/wallet_service/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUseCase_UpdateWallet_Deposit_Success(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	req := &entity.WalletRequest{
		WalletUUID: "test-uuid",
		Operation:  entity.OperationTypeDeposit,
		Amount:     50.0,
	}

	mockRepo.On("SelectForUpdate", ctx, req.WalletUUID, "FOR UPDATE", mock.AnythingOfType("func(context.Context, pgx.Tx, *entity.Wallet) error")).Run(func(args mock.Arguments) {
		callback := args.Get(3).(func(context.Context, pgx.Tx, *entity.Wallet) error)
		wallet := &entity.Wallet{
			WalletUUID: req.WalletUUID,
			Amount:     100.0,
		}
		mockRepo.On("SaveWallet", ctx, nil, mock.AnythingOfType("*entity.Wallet")).Return(nil).Once()

		callback(ctx, nil, wallet)
	}).Return(nil)

	walletUUID, err := useCase.UpdateWallet(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, req.WalletUUID, walletUUID)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_UpdateWallet_Withdraw_Success(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	req := &entity.WalletRequest{
		WalletUUID: "test-uuid",
		Operation:  entity.OperationTypeWithdraw,
		Amount:     30.0,
	}

	mockRepo.On("SelectForUpdate", ctx, req.WalletUUID, "FOR UPDATE", mock.AnythingOfType("func(context.Context, pgx.Tx, *entity.Wallet) error")).Run(func(args mock.Arguments) {
		callback := args.Get(3).(func(context.Context, pgx.Tx, *entity.Wallet) error)
		wallet := &entity.Wallet{
			WalletUUID: req.WalletUUID,
			Amount:     100.0,
		}
		mockRepo.On("SaveWallet", ctx, nil, mock.AnythingOfType("*entity.Wallet")).Return(nil).Once()

		callback(ctx, nil, wallet)
	}).Return(nil)

	walletUUID, err := useCase.UpdateWallet(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, req.WalletUUID, walletUUID)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_UpdateWallet_WalletNotFound(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	req := &entity.WalletRequest{
		WalletUUID: "non-existent-uuid",
		Operation:  entity.OperationTypeDeposit,
		Amount:     50.0,
	}

	mockRepo.On("SelectForUpdate", ctx, req.WalletUUID, "FOR UPDATE", mock.AnythingOfType("func(context.Context, pgx.Tx, *entity.Wallet) error")).Return(entity.WalletNotFound)

	walletUUID, err := useCase.UpdateWallet(ctx, req)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, entity.WalletNotFound))
	assert.Empty(t, walletUUID)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_UpdateWallet_DBError(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	req := &entity.WalletRequest{
		WalletUUID: "test-uuid",
		Operation:  entity.OperationTypeDeposit,
		Amount:     50.0,
	}

	mockRepo.On("SelectForUpdate", ctx, req.WalletUUID, "FOR UPDATE", mock.AnythingOfType("func(context.Context, pgx.Tx, *entity.Wallet) error")).Return(entity.DBError)

	walletUUID, err := useCase.UpdateWallet(ctx, req)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, entity.DBError))
	assert.Empty(t, walletUUID)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_UpdateWallet_CreateTransactionError(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	req := &entity.WalletRequest{
		WalletUUID: "test-uuid",
		Operation:  entity.OperationTypeDeposit,
		Amount:     50.0,
	}

	mockRepo.On("SelectForUpdate", ctx, req.WalletUUID, "FOR UPDATE", mock.AnythingOfType("func(context.Context, pgx.Tx, *entity.Wallet) error")).Return(entity.CreateTransactionError)

	walletUUID, err := useCase.UpdateWallet(ctx, req)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, entity.CreateTransactionError))
	assert.Empty(t, walletUUID)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_UpdateWallet_ZeroAmount(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	req := &entity.WalletRequest{
		WalletUUID: "test-uuid",
		Operation:  entity.OperationTypeDeposit,
		Amount:     0.0,
	}

	mockRepo.On("SelectForUpdate", ctx, req.WalletUUID, "FOR UPDATE", mock.AnythingOfType("func(context.Context, pgx.Tx, *entity.Wallet) error")).Run(func(args mock.Arguments) {
		callback := args.Get(3).(func(context.Context, pgx.Tx, *entity.Wallet) error)
		wallet := &entity.Wallet{
			WalletUUID: req.WalletUUID,
			Amount:     100.0,
		}
		mockRepo.On("SaveWallet", ctx, nil, mock.AnythingOfType("*entity.Wallet")).Return(nil).Once()

		callback(ctx, nil, wallet)
	}).Return(nil)

	walletUUID, err := useCase.UpdateWallet(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, req.WalletUUID, walletUUID)
	mockRepo.AssertExpectations(t)
}

func TestUseCase_UpdateWallet_LargeAmount(t *testing.T) {
	mockRepo := &mocks.MockRepository{}
	useCase := NewUseCase(mockRepo)

	ctx := context.Background()
	req := &entity.WalletRequest{
		WalletUUID: "test-uuid",
		Operation:  entity.OperationTypeDeposit,
		Amount:     999999.99,
	}

	mockRepo.On("SelectForUpdate", ctx, req.WalletUUID, "FOR UPDATE", mock.AnythingOfType("func(context.Context, pgx.Tx, *entity.Wallet) error")).Run(func(args mock.Arguments) {
		callback := args.Get(3).(func(context.Context, pgx.Tx, *entity.Wallet) error)
		wallet := &entity.Wallet{
			WalletUUID: req.WalletUUID,
			Amount:     100.0,
		}
		mockRepo.On("SaveWallet", ctx, nil, mock.AnythingOfType("*entity.Wallet")).Return(nil).Once()

		callback(ctx, nil, wallet)
	}).Return(nil)

	walletUUID, err := useCase.UpdateWallet(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, req.WalletUUID, walletUUID)
	mockRepo.AssertExpectations(t)
}
