-- +goose Up
-- +goose StatementBegin
INSERT INTO Wallets (wallet_uuid, balance )VALUES ('a1b2c3d4-e5f6-7890-abcd-ef1234567890', 500.50)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM Wallets WHERE wallet_uuid = 'a1b2c3d4-e5f6-7890-abcd-ef1234567890';
-- +goose StatementEnd
