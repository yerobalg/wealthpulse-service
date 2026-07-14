package usecase

import (
	"context"
	"strconv"

	"github.com/yerobalg/wealthpulse-service/helper/authcontext"
	errorLib "github.com/yerobalg/wealthpulse-service/helper/errors"
	"github.com/yerobalg/wealthpulse-service/helper/types"

	"github.com/yerobalg/wealthpulse-service/src/entity"
	"github.com/yerobalg/wealthpulse-service/src/repository"
)

// TransactionInterface exposes the transaction usecase surface. The per-asset-type
// helpers (CreateTransactionCrypto, …) are dispatched by a single CreateTransaction
// usecase per asset type.
type TransactionInterface interface {
	CreateTransactionCrypto(ctx context.Context, cryptoTrx entity.CryptoTransaction) error
}

type transaction struct {
	transactionRepo repository.TransactionInterface
	assetRepo       repository.AssetInterface
	assetTypeRepo   repository.AssetTypeInterface
	assetPriceRepo  repository.AssetPriceInterface
	txManager       TransactionManager
}

type TransactionInitParam struct {
	TransactionRepo repository.TransactionInterface
	AssetRepo       repository.AssetInterface
	AssetTypeRepo   repository.AssetTypeInterface
	AssetPriceRepo  repository.AssetPriceInterface
	TxManager       TransactionManager
}

func InitTransaction(param TransactionInitParam) TransactionInterface {
	return &transaction{
		transactionRepo: param.TransactionRepo,
		assetRepo:       param.AssetRepo,
		assetTypeRepo:   param.AssetTypeRepo,
		assetPriceRepo:  param.AssetPriceRepo,
		txManager:       param.TxManager,
	}
}

// CreateTransactionCrypto records one crypto buy/sell. It resolves the asset
// (fetching it from the price provider and persisting it on first sighting) and
// then inserts the supplied trade into the transactions table.
func (t *transaction) CreateTransactionCrypto(ctx context.Context, cryptoTrx entity.CryptoTransaction) error {
	return t.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		asset, err := t.resolveCryptoAsset(txCtx, cryptoTrx.CryptoAsset)
		if err != nil {
			return err
		}

		authUser := authcontext.GetUser(txCtx)
		trx := entity.Transaction{
			AssetID:         asset.ID,
			Type:            cryptoTransactionType(cryptoTrx.IsBuy),
			Quantity:        formatDecimal(cryptoTrx.Quantity),
			PriceUSD:        types.SafelyReference(formatDecimal(cryptoTrx.Price)),
			TransactionDate: cryptoTrx.Timestamp,
			CreatedBy:       &authUser.ID,
			UpdatedBy:       &authUser.ID,
		}

		if err := t.transactionRepo.Create(txCtx, &trx); err != nil {
			return errorLib.InternalServerError("")
		}

		return nil
	})
}

// resolveCryptoAsset returns the stored asset for the given crypto identity,
// creating it from the price provider the first time it is seen.
func (t *transaction) resolveCryptoAsset(ctx context.Context, cryptoAsset entity.CryptoAsset) (entity.Asset, error) {
	asset, err := t.assetRepo.GetByUniqueID(ctx, cryptoAsset.UniqueID)
	if err == nil {
		return asset, nil
	}
	if !errorLib.Is(err, errorLib.TypeNotFound) {
		return entity.Asset{}, err
	}

	return t.createCryptoAsset(ctx, cryptoAsset)
}

// createCryptoAsset fetches the asset metadata from the crypto price provider and
// persists it under the crypto asset type, returning the newly created asset.
func (t *transaction) createCryptoAsset(ctx context.Context, cryptoAsset entity.CryptoAsset) (entity.Asset, error) {
	prices, err := t.assetPriceRepo.GetCryptoPrices(ctx, entity.GetCryptoPricesParam{
		UniqueIDs: []string{cryptoAsset.UniqueID},
	})
	if err != nil {
		return entity.Asset{}, errorLib.InternalServerError("")
	}
	if len(prices) == 0 {
		return entity.Asset{}, errorLib.NotFound("Aset kripto")
	}

	assetType, err := t.assetTypeRepo.GetByCode(ctx, entity.AssetTypeCodeCrypto)
	if err != nil {
		return entity.Asset{}, err
	}

	price := prices[0]
	authUser := authcontext.GetUser(ctx)
	newAsset := entity.Asset{
		AssetTypeID: assetType.ID,
		Name:        price.Name,
		Ticker:      price.Ticker,
		UniqueID:    price.UniqueID,
		ImageURL:    types.SafelyReference(price.ImageURL),
		ExternalID:  types.SafelyReference(price.UniqueID),
		CreatedBy:   &authUser.ID,
		UpdatedBy:   &authUser.ID,
	}

	if err := t.assetRepo.Create(ctx, &newAsset); err != nil {
		return entity.Asset{}, errorLib.InternalServerError("")
	}

	return newAsset, nil
}

func cryptoTransactionType(isBuy bool) string {
	if isBuy {
		return entity.TransactionTypeBuy
	}
	return entity.TransactionTypeSell
}

// formatDecimal renders a float64 as a plain decimal string for the TEXT numeric
// columns, avoiding scientific notation and float-column precision loss.
func formatDecimal(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
