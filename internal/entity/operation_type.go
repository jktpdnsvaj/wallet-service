package entity

import walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"

type OperationType string

const (
	OperationTypeDeposit  OperationType = "DEPOSIT"
	OperationTypeWithdraw OperationType = "WITHDRAW"
)

func ConvertPBToOperationType(operationType walletV1.UpdateWalletRequestOperationType) OperationType {
	switch operationType {
	case walletV1.UpdateWalletRequestOperationTypeDEPOSIT:
		return OperationTypeDeposit
	default:
		return OperationTypeWithdraw
	}
}
