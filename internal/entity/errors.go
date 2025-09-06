package entity

import "errors"

var WalletNotFound = errors.New("wallet not found")
var DBError = errors.New("DB error")
var CreateTransactionError = errors.New("createTransaction error")
var InsufficientFunds = errors.New("insufficient funds")
