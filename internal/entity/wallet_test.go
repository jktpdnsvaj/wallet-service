package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWallet(t *testing.T) {
	t.Run("Wallet struct fields", func(t *testing.T) {
		wallet := Wallet{
			WalletUUID: "test-uuid-123",
			Amount:     100.50,
		}

		assert.Equal(t, "test-uuid-123", wallet.WalletUUID)
		assert.Equal(t, 100.50, wallet.Amount)
	})

	t.Run("Wallet with zero amount", func(t *testing.T) {
		wallet := Wallet{
			WalletUUID: "test-uuid-zero",
			Amount:     0.0,
		}

		assert.Equal(t, 0.0, wallet.Amount)
	})

	t.Run("Wallet with negative amount", func(t *testing.T) {
		wallet := Wallet{
			WalletUUID: "test-uuid-negative",
			Amount:     -50.0,
		}

		assert.Equal(t, -50.0, wallet.Amount)
	})

	t.Run("Wallet with large amount", func(t *testing.T) {
		wallet := Wallet{
			WalletUUID: "test-uuid-large",
			Amount:     999999.99,
		}

		assert.Equal(t, 999999.99, wallet.Amount)
	})

	t.Run("Wallet with empty UUID", func(t *testing.T) {
		wallet := Wallet{
			WalletUUID: "",
			Amount:     100.0,
		}

		assert.Empty(t, wallet.WalletUUID)
	})
}
