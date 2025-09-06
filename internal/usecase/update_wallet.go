package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/oleghehe/wallet_service/internal/entity"
)

func (u *UseCase) UpdateWallet(ctx context.Context, req *entity.WalletRequest) (string, error) {
	var walletUUID string
	err := u.repo.SelectForUpdate(ctx, req.WalletUUID, "FOR UPDATE", func(ctx context.Context, tx pgx.Tx, wallet *entity.Wallet) error {
		if req.Operation == entity.OperationTypeDeposit {
			wallet.Amount += req.Amount
		} else if req.Operation == entity.OperationTypeWithdraw {
			if wallet.Amount < req.Amount {
				return entity.InsufficientFunds
			}

			wallet.Amount -= req.Amount
		}

		if err := u.repo.SaveWallet(ctx, tx, wallet); err != nil {
			return fmt.Errorf("failed to save wallet: %w", err)
		}

		walletUUID = wallet.WalletUUID

		return nil
	})
	if err != nil {
		if errors.Is(err, entity.WalletNotFound) {
			return "", entity.WalletNotFound
		} else if errors.Is(err, entity.DBError) {
			return "", entity.DBError
		} else {
			return "", entity.CreateTransactionError
		}
	}

	return walletUUID, nil
}
