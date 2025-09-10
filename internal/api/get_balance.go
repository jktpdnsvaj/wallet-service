package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/oleghehe/wallet_service/internal/entity"
	walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"
)

func (s *Server) GetBalance(ctx context.Context, params walletV1.GetBalanceParams) (walletV1.GetBalanceRes, error) {
	balance, err := s.useCase.GetBalance(ctx, params.WalletUUID)
	if err != nil {
		if errors.Is(err, entity.WalletNotFound) {
			return &walletV1.NotFoundError{Code: http.StatusBadRequest, Message: err.Error()}, err
		}

		return &walletV1.InternalServerError{Code: http.StatusInternalServerError, Message: err.Error()}, err
	}
	return &walletV1.GetBalanceResponse{Balance: balance}, nil
}
