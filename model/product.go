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

func (p PostProduct) ToProduct() Product {
	return Product{
		ProductID:     p.ProductID,
		SKU:           p.SKU,
		PartnerSKU:    p.PartnerSKU,
		ProductName:   p.ProductName,
		AssetType:     p.AssetType,
		HasSerial:     p.HasSerial,
		HasExpiration: p.HasExpiration,
		Color:         p.Color,
		Size:          p.Size,
		Description:   p.Description,
		IsActive:      p.IsActive,
		Units:         p.Units,
		Categories:    p.Categories,
	}
}

type SimpleProduct struct {
	ProductID   int32   `json:"productId"`
	SKU         *string `json:"sku"`
	ProductName *string `json:"productName"`
	Color       *string `json:"color"`
	IsActive    bool    `json:"isActive"`
}

func (s SimpleProduct) ToPostProduct() PostProduct {
	return PostProduct{
		ProductID:   s.ProductID,
		SKU:         s.SKU,
		ProductName: s.ProductName,
		Color:       s.Color,
		IsActive:    s.IsActive,
	}
}

type ProductUri struct {
	ID uint `uri:"id" binding:"required,number"`
}
