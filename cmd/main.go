package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/oleghehe/wallet_service/internal/api"
	"github.com/oleghehe/wallet_service/internal/repository"
	"github.com/oleghehe/wallet_service/internal/usecase"
	walletV1 "github.com/oleghehe/wallet_service/pkg/openapi/wallet/v1"
)

func main() {
	ctx := context.Background()
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbURI := os.Getenv("DB_URI")
	dbReplicaURI := os.Getenv("DB_REPLICA_URI")
	localhost := os.Getenv("SERVER_HOST")
	port := os.Getenv("SERVER_PORT")

	master, err := pgxpool.New(ctx, dbURI)
	if err != nil {
		log.Fatalf("Failed to connect to master: %v", err)
	}
	defer master.Close()

	replica, err := pgxpool.New(ctx, dbReplicaURI)
	if err != nil {
		log.Fatalf("Failed to connect to replica: %v", err)
	}
	defer replica.Close()

	repo := repository.NewRepository(master, replica)

	useCase := usecase.NewUseCase(repo)

	api := api.NewServer(useCase)

	serv, err := walletV1.NewServer(api)
	if err != nil {
		log.Fatal("Error creating server")
	}

	server := &http.Server{
		Addr:    net.JoinHostPort(localhost, port),
		Handler: serv,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Server starting on :%s", port)
		if err = server.ListenAndServe(); err != nil && !errors.Is(http.ErrServerClosed, err) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err = server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server stopped gracefully")
}
