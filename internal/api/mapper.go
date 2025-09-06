package api

import (
	"github.com/oleghehe/wallet_service/internal/entity"
	walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"
)

func ConvertPBToEntity(wallet *walletV1.UpdateWalletRequest) *entity.WalletRequest {
	return &entity.WalletRequest{
		WalletUUID: wallet.WalletUUID,
		Operation:  entity.ConvertStringToOperationType(wallet.OperationType),
		Amount:     wallet.Amount,
	}
}
