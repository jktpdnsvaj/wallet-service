package usecase

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/oleghehe/wallet_service/internal/entity"
)

type (
	Repository interface {
		GetBalanceByUUID(ctx context.Context, uuid string) (float64, error)
		SaveWallet(ctx context.Context, tx pgx.Tx, wallet *entity.Wallet) error
		SelectForUpdate(ctx context.Context,
			walletUUID string,
			lockOption string,
			callback func(ctx context.Context, tx pgx.Tx, wallet *entity.Wallet) error) error
	}
)
