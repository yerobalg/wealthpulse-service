package repository

import (
	"context"

	"github.com/yerobalg/wealthpulse-service/helper/db"
	"github.com/yerobalg/wealthpulse-service/helper/errors"

	"github.com/yerobalg/wealthpulse-service/src/entity"
)

type AssetTypeInterface interface {
	GetByCode(ctx context.Context, code string) (entity.AssetType, error)
}

type assetType struct {
	db db.DB
}

func InitAssetType(db db.DB) AssetTypeInterface {
	return &assetType{db: db}
}

func (a *assetType) GetByCode(ctx context.Context, code string) (entity.AssetType, error) {
	var result entity.AssetType

	res := a.db.Get(ctx).Where("code = ?", code).First(&result)
	if res.RowsAffected == 0 {
		return result, errors.NotFound("Tipe aset")
	} else if res.Error != nil {
		return result, res.Error
	}

	return result, nil
}
