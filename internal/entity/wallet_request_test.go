package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWalletRequest(t *testing.T) {
	t.Run("WalletRequest struct fields", func(t *testing.T) {
		req := WalletRequest{
			WalletUUID: "test-uuid-123",
			Operation:  OperationTypeDeposit,
			Amount:     100.50,
		}

		assert.Equal(t, "test-uuid-123", req.WalletUUID)
		assert.Equal(t, OperationTypeDeposit, req.Operation)
		assert.Equal(t, 100.50, req.Amount)
	})

	t.Run("WalletRequest with withdraw operation", func(t *testing.T) {
		req := WalletRequest{
			WalletUUID: "test-uuid-456",
			Operation:  OperationTypeWithdraw,
			Amount:     50.25,
		}

		assert.Equal(t, OperationTypeWithdraw, req.Operation)
	})

	t.Run("WalletRequest with zero amount", func(t *testing.T) {
		req := WalletRequest{
			WalletUUID: "test-uuid-789",
			Operation:  OperationTypeDeposit,
			Amount:     0.0,
		}

		assert.Equal(t, 0.0, req.Amount)
	})

	t.Run("WalletRequest with negative amount", func(t *testing.T) {
		req := WalletRequest{
			WalletUUID: "test-uuid-negative",
			Operation:  OperationTypeWithdraw,
			Amount:     -10.0,
		}

		assert.Equal(t, -10.0, req.Amount)
	})
}
