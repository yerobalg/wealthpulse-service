package repository

import (
	"context"

	"github.com/yerobalg/wealthpulse-service/helper/db"
	"github.com/yerobalg/wealthpulse-service/helper/errors"

	"github.com/yerobalg/wealthpulse-service/src/entity"
)

type AssetInterface interface {
	GetByUniqueID(ctx context.Context, uniqueID string) (entity.Asset, error)
	Create(ctx context.Context, asset *entity.Asset) error
}

type asset struct {
	db db.DB
}

func InitAsset(db db.DB) AssetInterface {
	return &asset{db: db}
}

func (a *asset) GetByUniqueID(ctx context.Context, uniqueID string) (entity.Asset, error) {
	var result entity.Asset

	res := a.db.Get(ctx).Where("unique_id = ?", uniqueID).First(&result)
	if res.RowsAffected == 0 {
		return result, errors.NotFound("Aset")
	} else if res.Error != nil {
		return result, res.Error
	}

	return result, nil
}

func (a *asset) Create(ctx context.Context, asset *entity.Asset) error {
	return a.db.Get(ctx).Create(asset).Error
}
