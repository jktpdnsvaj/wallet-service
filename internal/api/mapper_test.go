package api

import (
	"testing"

	"github.com/oleghehe/wallet_service/internal/entity"
	walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"
	"github.com/stretchr/testify/assert"
)

func TestConvertPBToEntity(t *testing.T) {
	tests := []struct {
		name     string
		input    *walletV1.UpdateWalletRequest
		expected *entity.WalletRequest
	}{
		{
			name: "Convert DEPOSIT request",
			input: &walletV1.UpdateWalletRequest{
				WalletUUID:    "test-uuid-123",
				OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
				Amount:        100.50,
			},
			expected: &entity.WalletRequest{
				WalletUUID: "test-uuid-123",
				Operation:  entity.OperationTypeDeposit,
				Amount:     100.50,
			},
		},
		{
			name: "Convert WITHDRAW request",
			input: &walletV1.UpdateWalletRequest{
				WalletUUID:    "test-uuid-456",
				OperationType: walletV1.UpdateWalletRequestOperationTypeWITHDRAW,
				Amount:        50.25,
			},
			expected: &entity.WalletRequest{
				WalletUUID: "test-uuid-456",
				Operation:  entity.OperationTypeWithdraw,
				Amount:     50.25,
			},
		},
		{
			name: "Convert request with zero amount",
			input: &walletV1.UpdateWalletRequest{
				WalletUUID:    "test-uuid-zero",
				OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
				Amount:        0.0,
			},
			expected: &entity.WalletRequest{
				WalletUUID: "test-uuid-zero",
				Operation:  entity.OperationTypeDeposit,
				Amount:     0.0,
			},
		},
		{
			name: "Convert request with negative amount",
			input: &walletV1.UpdateWalletRequest{
				WalletUUID:    "test-uuid-negative",
				OperationType: walletV1.UpdateWalletRequestOperationTypeWITHDRAW,
				Amount:        -10.0,
			},
			expected: &entity.WalletRequest{
				WalletUUID: "test-uuid-negative",
				Operation:  entity.OperationTypeWithdraw,
				Amount:     -10.0,
			},
		},
		{
			name: "Convert request with large amount",
			input: &walletV1.UpdateWalletRequest{
				WalletUUID:    "test-uuid-large",
				OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
				Amount:        999999.99,
			},
			expected: &entity.WalletRequest{
				WalletUUID: "test-uuid-large",
				Operation:  entity.OperationTypeDeposit,
				Amount:     999999.99,
			},
		},
		{
			name: "Convert request with empty UUID",
			input: &walletV1.UpdateWalletRequest{
				WalletUUID:    "",
				OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
				Amount:        100.0,
			},
			expected: &entity.WalletRequest{
				WalletUUID: "",
				Operation:  entity.OperationTypeDeposit,
				Amount:     100.0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertPBToEntity(tt.input)

			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.WalletUUID, result.WalletUUID)
			assert.Equal(t, tt.expected.Operation, result.Operation)
			assert.Equal(t, tt.expected.Amount, result.Amount)
		})
	}
}

func TestConvertPBToEntity_OperationTypeMapping(t *testing.T) {
	t.Run("DEPOSIT operation type mapping", func(t *testing.T) {
		req := &walletV1.UpdateWalletRequest{
			WalletUUID:    "test-uuid",
			OperationType: walletV1.UpdateWalletRequestOperationTypeDEPOSIT,
			Amount:        100.0,
		}

		result := ConvertPBToEntity(req)

		assert.Equal(t, entity.OperationTypeDeposit, result.Operation)
	})

	t.Run("WITHDRAW operation type mapping", func(t *testing.T) {
		req := &walletV1.UpdateWalletRequest{
			WalletUUID:    "test-uuid",
			OperationType: walletV1.UpdateWalletRequestOperationTypeWITHDRAW,
			Amount:        100.0,
		}

		result := ConvertPBToEntity(req)

		assert.Equal(t, entity.OperationTypeWithdraw, result.Operation)
	})
}
