package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oleghehe/wallet_service/internal/entity"
)

const (
	tableName = "wallets"
)

type Repository struct {
	master  *pgxpool.Pool
	replica *pgxpool.Pool
}

func NewRepository(master *pgxpool.Pool, replica *pgxpool.Pool) *Repository {
	return &Repository{master: master, replica: replica}
}

func (r *Repository) GetBalanceByUUID(ctx context.Context, uuid string) (float64, error) {
	query, args, err := sq.Select("balance").From(tableName).Where(sq.Eq{"wallet_uuid": uuid}).ToSql()
	if err != nil {
		return 0, entity.DBError
	}

	row := r.replica.QueryRow(ctx, query, args...)

	var balance float64
	if err = row.Scan(&balance); err != nil {
		return 0, entity.WalletNotFound
	}

	return balance, nil
}

func (r *Repository) SaveWallet(ctx context.Context, tx pgx.Tx, wallet *entity.Wallet) error {
	query, args, err := sq.Update(tableName).Where(sq.Eq{"wallet_uuid": wallet.WalletUUID}).Set("balance", wallet.Amount).ToSql()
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
	tx, err := r.master.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	})
	if err != nil {
		return entity.CreateTransactionError
	}

	committed := false
	defer func() {
		if !committed && tx != nil {
			tx.Rollback(ctx)
		}
	}()

	query, args, err := sq.Select("*").From(tableName).Where(sq.Eq{"wallet_uuid": walletUUID}).Suffix(lockOption).ToSql()
	if err != nil {
		return entity.DBError
	}

	row := tx.QueryRow(ctx, query, args...)

	var wallet Wallet
	err = row.Scan(
		&wallet.WalletUUID,
		&wallet.Amount,
	)
	if err != nil {
		return entity.WalletNotFound
	}

	if err = callback(ctx, tx, wallet.ConvertModelToEntity()); err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	committed = true

	return nil
}
