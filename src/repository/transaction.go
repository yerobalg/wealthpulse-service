package repository

import (
	"context"

	"github.com/yerobalg/wealthpulse-service/helper/db"

	"github.com/yerobalg/wealthpulse-service/src/entity"
)

type TransactionInterface interface {
	Create(ctx context.Context, transaction *entity.Transaction) error
}

type transaction struct {
	db db.DB
}

func InitTransaction(db db.DB) TransactionInterface {
	return &transaction{db: db}
}

func (t *transaction) Create(ctx context.Context, transaction *entity.Transaction) error {
	return t.db.Get(ctx).Create(transaction).Error
}
