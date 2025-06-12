package models

import (
	"strings"
	"time"

	category "gitlab.com/whodo-projects/saas/whodo-api-categories/shared/models"
	stockgroup "gitlab.com/whodo-projects/saas/whodo-api-stock_group/shared/models"
)

// ----------------------------------------------------
// Tabela principal de Produto
// ----------------------------------------------------
type Product struct {
	ID          uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	Title       string `json:"title"`
	ProductType string `json:"product_type"` // fisical, digital

	Vendor string `json:"vendor"` // Marca
	Status string `json:"status"` // Ex: "draft", "active", etc.

	SKU            string  `json:"sku"`
	Barcode        string  `json:"barcode"`
	Price          float64 `json:"price"`
	Discount       float64 `json:"discount"`
	CompareAtPrice float64 `json:"compare_at_price"`

	Weight float64 `json:"weight"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Depth  float64 `json:"depth"`

	// Datas
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	PublishedAt *time.Time `json:"published_at"`

	// Exemplo de relacionamentos
	SEO      *ProductSEO     `json:"seo" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:ProductID"`
	Images   *[]ProductImage `json:"images" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:ProductID"`
	Variants *[]Variant      `json:"variants" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:ProductID"`

	// Relação N:N com Categories (via tabela de junção ProductCategory)
	Categories *[]category.Category `json:"categories" gorm:"many2many:product_categories;"`

	ShowInStore  bool `json:"show_in_store"`
	FreeShipping bool `json:"free_shipping"`

	// Relação N:N com Tags (via tabela de junção ProductTag)
	Tags []Tag `json:"tags" gorm:"many2many:product_tags;"`

	// Grupo de estoque (relacionamento opcional)
	StockGroupID *uint                  `json:"stock_group_id"`
	StockGroup   *stockgroup.StockGroup `json:"stock_group" gorm:"foreignKey:StockGroupID"`
}

// ----------------------------------------------------
// Tabela para SEO (um-para-um com Product)
// ----------------------------------------------------
type ProductSEO struct {
	ID              uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	ProductID       uint   `json:"product_id" gorm:"uniqueIndex"` // Garantir 1:1
	MetaTitle       string `json:"meta_title"`
	MetaDescription string `json:"meta_description"`
	Slug            string `json:"slug"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ----------------------------------------------------
// Tabela para imagens do produto (um-para-muitos)
// ----------------------------------------------------
type ProductImage struct {
	ID        uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	ProductID uint   `json:"product_id" gorm:"index"`
	URL       string `json:"url"`
	AltText   string `json:"alt_text"`
	SortOrder int    `json:"sort_order"` // ordem de exibição

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ----------------------------------------------------
// Tabela de variações (um-para-muitos com Product)
// ----------------------------------------------------
type Variant struct {
	ID        uint    `json:"id" gorm:"primaryKey;autoIncrement"`
	ProductID uint    `json:"product_id" gorm:"index"`
	Title     string  `json:"title"` // Ex: "Camisa Azul - M"
	Price     float64 `json:"price"`
	SKU       string  `json:"sku"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Tabela de junção gerada automaticamente por "many2many:product_categories;"
type ProductCategory struct {
	ProductID  uint `gorm:"primaryKey"`
	CategoryID uint `gorm:"primaryKey"`
}

// ----------------------------------------------------
// Tags e relação N:N
// ----------------------------------------------------
type Tag struct {
	ID   uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	Name string `json:"name"`
	Slug string `json:"slug"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProductTag struct {
	ProductID uint `gorm:"primaryKey"`
	TagID     uint `gorm:"primaryKey"`
}

// ----------------------------------------------------
// Inventory (opcional)
// ----------------------------------------------------
type Inventory struct {
	ID        uint `json:"id" gorm:"primaryKey;autoIncrement"`
	ProductID uint `json:"product_id" gorm:"index"`

	Quantity        int    `json:"quantity"`
	InventoryPolicy string `json:"inventory_policy"`   // "continue", "deny" etc.
	Management      string `json:"management"`         // "manual", "shopify" etc.
	AllowOutOfStock bool   `json:"allow_out_of_stock"` // Permite comprar sem ter estoque?

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ----------------------------------------------------
// ProductsResponse é um wrapper para retorno em lote
// ----------------------------------------------------
type ProductsResponse struct {
	Products []Product `json:"products"`
}

// ----------------------------------------------------
// Função utilitária para paginação (Link Header)
// ----------------------------------------------------
func ExtractNextPageURL(linkHeader string) string {
	if linkHeader == "" {
		return ""
	}
	links := strings.Split(linkHeader, ",")
	for _, linkPart := range links {
		if strings.Contains(linkPart, `rel="next"`) {
			start := strings.Index(linkPart, "<")
			end := strings.Index(linkPart, ">")
			if start >= 0 && end > start {
				return linkPart[start+1 : end]
			}
		}
	}
	return ""
}

// ----------------------------------------------------
// Comentado StockGroup pois agora vem de outro módulo
// ----------------------------------------------------
/*
type StockGroup struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name       string    `json:"name"`
	Identifier string    `json:"identifier"`
	Category   string    `json:"category"`
	Color      string    `json:"color"`
	Size       string    `json:"size"`
	StockValue float64   `json:"stock_value"`
	CreatedAt  time.Time `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP"`
}
*/
