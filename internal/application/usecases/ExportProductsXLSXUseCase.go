package usecases

import (
	"bytes"
	"fmt"
	"strings"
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
		"ID", "Title", "SKU", "ProductType", "Vendor", "Status", "Barcode",
		"Description",
		"ShowInStore", "FreeShipping",
		"Price", "Discount", "CompareAtPrice",
		"Weight", "Width", "Height", "Depth",
		"MetaTitle", "MetaDescription", "Slug",
		"Categorias",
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

		var metaTitle, metaDescription, slug string
		if product.SEO != nil {
			metaTitle = product.SEO.MetaTitle
			metaDescription = product.SEO.MetaDescription
			slug = product.SEO.Slug
		}

		var categorias string
		if product.Categories != nil && len(*product.Categories) > 0 {
			var names []string
			for _, cat := range *product.Categories {
				names = append(names, cat.Name)
			}
			categorias = strings.Join(names, ", ")
		}

		values := []interface{}{
			product.ID,
			product.Title,
			product.SKU,
			product.ProductType,
			product.Vendor,
			product.Status,
			product.Barcode,
			product.Description,
			boolToSimNao(product.ShowInStore),
			boolToSimNao(product.FreeShipping),
			product.Price,
			product.Discount,
			product.CompareAtPrice,
			product.Weight,
			product.Width,
			product.Height,
			product.Depth,
			metaTitle,
			metaDescription,
			slug,
			categorias,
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
