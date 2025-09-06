package api

import (
	"context"
	"github.com/oleghehe/wallet_service/internal/entity"
)

type (
	UseCase interface {
		GetBalance(ctx context.Context, uuid string) (float64, error)
		UpdateWallet(ctx context.Context, request *entity.WalletRequest) (string, error)
	}
)
