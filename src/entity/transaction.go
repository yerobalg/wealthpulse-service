package entity

import (
	"gorm.io/gorm"
)

const (
	TransactionTypeBuy  = "buy"
	TransactionTypeSell = "sell"
)

type Transaction struct {
	ID        int64          `gorm:"primary_key" json:"id"`
	CreatedAt int64          `json:"createdAt"`
	UpdatedAt int64          `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	CreatedBy *int64         `json:"createdBy" gorm:"default:null"`
	UpdatedBy *int64         `json:"updatedBy" gorm:"default:null"`
	DeletedBy *int64         `json:"deletedBy" gorm:"default:null"`

	AssetID           int64   `json:"assetId" gorm:"index;not null"`
	Type              string  `json:"type" gorm:"not null;type:text"`
	Quantity          string  `json:"quantity" gorm:"not null;type:text"`
	PriceUSD          *string `json:"priceUsd" gorm:"type:text;default:null"`
	PriceIDR          *string `json:"priceIdr" gorm:"type:text;default:null"`
	AnnualReturnBonds *string `json:"annualReturnBonds" gorm:"type:text;default:null"`
	TransactionDate   int64   `json:"transactionDate" gorm:"index;not null"`
	Notes             *string `json:"notes" gorm:"type:text;default:null"`

	Asset Asset `json:"asset" gorm:"foreignKey:AssetID"`
}

// CryptoAsset identifies a crypto asset for a transaction: Ticker is the symbol
// (e.g. "BTC") and UniqueID is the provider's stable id (CoinGecko id, e.g.
// "bitcoin") used to look the asset up or fetch it from the price provider.
type CryptoAsset struct {
	Ticker   string
	UniqueID string
}

// CryptoTransaction is one crypto buy/sell to record. Quantity and Price are the
// user-entered trade amounts (Price in USD), Timestamp is the trade date in epoch
// seconds, and IsBuy distinguishes a buy from a sell.
type CryptoTransaction struct {
	CryptoAsset CryptoAsset
	Timestamp   int64
	Quantity    float64
	Price       float64
	IsBuy       bool
}
