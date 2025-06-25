// internal/application/dto/ProductXLSX.go
package dto

type ProductXLSX struct {
	ID             *uint
	Title          string
	ProductType    string
	Vendor         string
	Status         string
	SKU            string
	Barcode        string
	Price          float64
	Discount       float64
	CompareAtPrice float64
	Weight         float64
	Width          float64
	Height         float64
	Depth          float64
	Description    string
	ShowInStore    bool
	FreeShipping   bool
	ImageURL       string
}
