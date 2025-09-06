package api

import (
	"testing"

	"github.com/oleghehe/wallet_service/internal/api/mocks"
	walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"
	"github.com/stretchr/testify/assert"
)

func TestNewServer(t *testing.T) {
	mockUseCase := &mocks.MockUseCase{}
	server := NewServer(mockUseCase)

	assert.NotNil(t, server)
	assert.Equal(t, mockUseCase, server.useCase)
}

func TestServer_ImplementsUnimplementedHandler(t *testing.T) {
	mockUseCase := &mocks.MockUseCase{}
	server := NewServer(mockUseCase)

	var handler walletV1.Handler = server
	assert.NotNil(t, handler)
}
