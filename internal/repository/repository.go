package repository

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oleghehe/wallet_service/internal/entity"
)

const (
	tableName = "wallets"
)

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

type Repository struct {
	master  *pgxpool.Pool
	replica *pgxpool.Pool
}

func NewRepository(master *pgxpool.Pool, replica *pgxpool.Pool) *Repository {
	return &Repository{master: master, replica: replica}
}

func (r *Repository) GetBalanceByUUID(ctx context.Context, uuid string) (float64, error) {
	query, args, err := psql.Select("balance").From(tableName).Where(sq.Eq{"wallet_uuid": uuid}).ToSql()
	if err != nil {
		return 0, entity.DBError
	}

	row := r.replica.QueryRow(ctx, query, args...)

	var balance float64
	if err = row.Scan(&balance); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, entity.WalletNotFound
		}
		return 0, entity.DBError
	}

	return balance, nil
}

func (r *Repository) SaveWallet(ctx context.Context, tx pgx.Tx, wallet *entity.Wallet) error {
	query, args, err := psql.Update(tableName).Where(sq.Eq{"wallet_uuid": wallet.WalletUUID}).Set("balance", wallet.Amount).ToSql()
	if err != nil {
		return entity.DBError
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update wallet balance: %w", err)
	}

	return nil
}

func (r *Repository) SelectForUpdate(ctx context.Context,
	walletUUID string,
	lockOption string,
	callback func(ctx context.Context, tx pgx.Tx, wallet *entity.Wallet) error) error {

	tx, err := r.master.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", entity.DBError)
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	query, args, err := psql.Select("wallet_uuid", "balance").From(tableName).Where(sq.Eq{"wallet_uuid": walletUUID}).Suffix(lockOption).ToSql()
	if err != nil {
		return fmt.Errorf("failed to build select query: %w", entity.DBError)
	}

	row := tx.QueryRow(ctx, query, args...)

	var wallet entity.Wallet
	if err = row.Scan(&wallet.WalletUUID, &wallet.Amount); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.WalletNotFound
		}
		return fmt.Errorf("failed to scan wallet: %w", entity.DBError)
	}

	return callback(ctx, tx, &wallet)
}
