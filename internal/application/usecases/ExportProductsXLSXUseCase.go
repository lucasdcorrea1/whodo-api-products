package usecases

import (
	"bytes"
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/repository"
)

type ExportProductsXLSXUseCase struct {
	ProductRepo repository.ProductRepository
}

func NewExportProductsXLSXUseCase(repo repository.ProductRepository) *ExportProductsXLSXUseCase {
	return &ExportProductsXLSXUseCase{ProductRepo: repo}
}

func (uc *ExportProductsXLSXUseCase) Execute(companyID uint) ([]byte, string, error) {
	products, err := uc.ProductRepo.FindByCompanyID(companyID)
	if err != nil {
		return nil, "", err
	}

	file := excelize.NewFile()
	sheet := "Produtos"
	file.NewSheet(sheet)
	file.DeleteSheet("Sheet1")

	headers := []string{
		"ID", "Title", "ProductType", "Vendor", "Status",
		"SKU", "Barcode", "Price", "Discount", "CompareAtPrice",
		"Weight", "Width", "Height", "Depth",
		"Description", "ShowInStore", "FreeShipping",
		"ImageURL",
	}

	for colIdx, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		file.SetCellValue(sheet, cell, header)
	}

	for rowIdx, product := range products {
		row := rowIdx + 2

		var imageURL string
		if product.Images != nil && len(*product.Images) > 0 {
			imageURL = (*product.Images)[0].URL
		}

		values := []interface{}{
			product.ID,
			product.Title,
			product.ProductType,
			product.Vendor,
			product.Status,
			product.SKU,
			product.Barcode,
			product.Price,
			product.Discount,
			product.CompareAtPrice,
			product.Weight,
			product.Width,
			product.Height,
			product.Depth,
			product.Description,
			boolToSimNao(product.ShowInStore),
			boolToSimNao(product.FreeShipping),
			imageURL,
		}

		for colIdx, val := range values {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, row)
			file.SetCellValue(sheet, cell, val)
		}
	}

	var buf bytes.Buffer
	if err := file.Write(&buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("produtos_export_%s.xlsx", time.Now().Format("2006-01-02"))
	return buf.Bytes(), filename, nil
}

func boolToSimNao(b bool) string {
	if b {
		return "Sim"
	}
	return "Não"
}
