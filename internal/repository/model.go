package repository

import "github.com/oleghehe/wallet_service/internal/entity"

type Wallet struct {
	WalletUUID string
	Amount     float64
}

func (w Wallet) ConvertModelToEntity() *entity.Wallet {
	return &entity.Wallet{
		WalletUUID: w.WalletUUID,
		Amount:     w.Amount,
	}
}
