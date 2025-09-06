package usecase

import (
	"context"
	"github.com/go-faster/errors"
	"github.com/oleghehe/wallet_service/internal/entity"
)

func (u *UseCase) GetBalance(ctx context.Context, uuid string) (float64, error) {
	balance, err := u.repo.GetBalanceByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, entity.WalletNotFound) {
			return 0, entity.WalletNotFound
		}
		return 0, entity.DBError
	}

	return balance, nil
}
