package entity

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "WalletNotFound error",
			err:      WalletNotFound,
			expected: "wallet not found",
		},
		{
			name:     "DBError error",
			err:      DBError,
			expected: "DB error",
		},
		{
			name:     "CreateTransactionError error",
			err:      CreateTransactionError,
			expected: "createTransaction error",
		},
		{
			name:     "InsufficientFunds error",
			err:      InsufficientFunds,
			expected: "insufficient funds",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.err.Error())
		})
	}
}

func TestErrorComparison(t *testing.T) {
	t.Run("WalletNotFound comparison", func(t *testing.T) {
		assert.True(t, errors.Is(WalletNotFound, WalletNotFound))
	})

	t.Run("DBError comparison", func(t *testing.T) {
		assert.True(t, errors.Is(DBError, DBError))
	})

	t.Run("CreateTransactionError comparison", func(t *testing.T) {
		assert.True(t, errors.Is(CreateTransactionError, CreateTransactionError))
	})

	t.Run("InsufficientFunds comparison", func(t *testing.T) {
		assert.True(t, errors.Is(InsufficientFunds, InsufficientFunds))
	})
}
