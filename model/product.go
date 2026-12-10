package model

import (
	"time"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
	"gorm.io/datatypes"
)

type ProductCategory struct {
	CategoryID   int32   `json:"categoryId"`
	CategoryName *string `json:"categoryName"`
}

// Product represents the GORM database model and API DTO mapping
type Product struct {
	ID            uint                                 `gorm:"primaryKey;autoIncrement" json:"-"`
	ProductID     int32                                `gorm:"uniqueIndex;not null" json:"productId"`
	SKU           *string                              `gorm:"type:varchar(100);index" json:"sku"`
	PartnerSKU    *string                              `gorm:"type:varchar(100);index" json:"partnerSKU"`
	ProductName   *string                              `gorm:"type:varchar(255)" json:"productName"`
	AssetType     *string                              `gorm:"type:varchar(50)" json:"assetType"`
	HasSerial     bool                                 `gorm:"not null;default:false" json:"hasSerial"`
	HasExpiration bool                                 `gorm:"not null;default:false" json:"hasExpiration"`
	Color         *string                              `gorm:"type:varchar(100)" json:"color"`
	Size          *string                              `gorm:"type:varchar(100)" json:"size"`
	Description   *string                              `gorm:"type:text" json:"description"`
	IsActive      bool                                 `gorm:"not null;default:true" json:"isActive"`
	Units         pq.StringArray                       `gorm:"type:text[]" json:"units"`
	Categories    datatypes.JSONSlice[ProductCategory] `gorm:"type:jsonb" json:"categories"`
	CreatedAt     time.Time                            `json:"createdAt"`
	UpdatedAt     time.Time                            `json:"updatedAt"`
}

type PostProduct struct {
	ProductID     int32                                `gorm:"uniqueIndex;not null" json:"productId"`
	SKU           *string                              `gorm:"type:varchar(100);index" json:"sku"`
	PartnerSKU    *string                              `gorm:"type:varchar(100);index" json:"partnerSKU"`
	ProductName   *string                              `gorm:"type:varchar(255)" json:"productName"`
	AssetType     *string                              `gorm:"type:varchar(50)" json:"assetType"`
	HasSerial     bool                                 `gorm:"not null;default:false" json:"hasSerial"`
	HasExpiration bool                                 `gorm:"not null;default:false" json:"hasExpiration"`
	Color         *string                              `gorm:"type:varchar(100)" json:"color"`
	Size          *string                              `gorm:"type:varchar(100)" json:"size"`
	Description   *string                              `gorm:"type:text" json:"description"`
	IsActive      bool                                 `gorm:"not null;default:true" json:"isActive"`
	Units         pq.StringArray                       `gorm:"type:text[]" json:"units"`
	Categories    datatypes.JSONSlice[ProductCategory] `gorm:"type:jsonb" json:"categories"`
	CreatedAt     time.Time                            `json:"createdAt"`
	UpdatedAt     time.Time                            `json:"updatedAt"`
}
