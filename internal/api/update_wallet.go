package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/oleghehe/wallet_service/internal/entity"
	walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"
)

func (s *Server) UpdateWallet(ctx context.Context, req *walletV1.UpdateWalletRequest) (walletV1.UpdateWalletRes, error) {
	uuid, err := s.useCase.UpdateWallet(ctx, ConvertPBToEntity(req))
	if err != nil {
		if errors.Is(err, entity.WalletNotFound) {
			return &walletV1.NotFoundError{Code: http.StatusBadRequest, Message: err.Error()}, err
		}

		return &walletV1.InternalServerError{Code: http.StatusInternalServerError, Message: err.Error()}, err
	}

	return &walletV1.UpdateWalletResponse{WalletUUID: uuid}, nil
}
