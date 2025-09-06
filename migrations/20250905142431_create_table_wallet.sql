-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS Wallets (
   wallet_uuid VARCHAR(255) PRIMARY KEY,
   balance NUMERIC(10, 2)
   );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS Wallets;
-- +goose StatementEnd
