package entity

type WalletRequest struct {
	WalletUUID string
	Operation  OperationType
	Amount     float64
}
