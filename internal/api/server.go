package api

import (
	walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"
)

type Server struct {
	walletV1.UnimplementedHandler
	useCase UseCase
}

func NewServer(useCase UseCase) *Server {
	return &Server{useCase: useCase}
}
