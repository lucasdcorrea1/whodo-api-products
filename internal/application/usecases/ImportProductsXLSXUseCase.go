// internal/application/usecases/import_products_xlsx.go
package usecases

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/repository"
)

type ImportResult struct {
	Inserted int
	Updated  int
	Errors   []string
}

type ImportProductsXLSXUseCase struct {
	ProductRepo repository.ProductRepository
}

func NewImportProductsXLSXUseCase(repo repository.ProductRepository) *ImportProductsXLSXUseCase {
	return &ImportProductsXLSXUseCase{ProductRepo: repo}
}

func (uc *ImportProductsXLSXUseCase) Execute(filePath string) (*ImportResult, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, err
	}

	rows, err := f.GetRows("Produtos")
	if err != nil {
		return nil, err
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("planilha sem dados")
	}

	header := rows[0]
	colMap := map[string]int{}
	for i, col := range header {
		colMap[strings.ToLower(col)] = i
	}

	result := &ImportResult{}

	for i, row := range rows[1:] {
		var produto models.Product
		var idParsed uint64

		if col, ok := colMap["id"]; ok && col < len(row) && row[col] != "" {
			idParsed, err = strconv.ParseUint(row[col], 10, 64)
			if err == nil {
				produto.ID = uint(idParsed)
			}
		}

		if col, ok := colMap["title"]; ok && col < len(row) {
			produto.Title = row[col]
		}
		if col, ok := colMap["sku"]; ok && col < len(row) {
			produto.SKU = row[col]
		}

		produto.ProductType = safeGet(row, colMap, "product_type")
		produto.Vendor = safeGet(row, colMap, "vendor")
		produto.Status = safeGet(row, colMap, "status")
		produto.Barcode = safeGet(row, colMap, "barcode")
		produto.Description = safeGet(row, colMap, "description")
		produto.ShowInStore = safeBool(row, colMap, "show_in_store")
		produto.FreeShipping = safeBool(row, colMap, "free_shipping")
		produto.Price = safeFloat(row, colMap, "price")
		produto.Discount = safeFloat(row, colMap, "discount")
		produto.CompareAtPrice = safeFloat(row, colMap, "compare_at_price")
		produto.Weight = safeFloat(row, colMap, "weight")
		produto.Width = safeFloat(row, colMap, "width")
		produto.Height = safeFloat(row, colMap, "height")
		produto.Depth = safeFloat(row, colMap, "depth")

		produto.UpdatedAt = time.Now()

		if produto.ID > 0 {
			existing, err := uc.ProductRepo.FindByID(produto.ID)
			if err == nil && existing != nil {
				produto.CreatedAt = existing.CreatedAt
				if err := uc.ProductRepo.Update(&produto); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("Erro ao atualizar linha %d: %v", i+2, err))
				} else {
					result.Updated++
				}
			} else {
				result.Errors = append(result.Errors, fmt.Sprintf("ID não encontrado na linha %d", i+2))
			}
		} else {
			produto.CreatedAt = time.Now()
			if err := uc.ProductRepo.Create(&produto); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("Erro ao inserir linha %d: %v", i+2, err))
			} else {
				result.Inserted++
			}
		}
	}

	return result, nil
}

func safeGet(row []string, colMap map[string]int, key string) string {
	if col, ok := colMap[strings.ToLower(key)]; ok && col < len(row) {
		return strings.TrimSpace(row[col])
	}
	return ""
}

func safeFloat(row []string, colMap map[string]int, key string) float64 {
	val := safeGet(row, colMap, key)
	if f, err := strconv.ParseFloat(val, 64); err == nil {
		return f
	}
	return 0
}

func safeBool(row []string, colMap map[string]int, key string) bool {
	val := strings.ToLower(safeGet(row, colMap, key))
	return val == "true" || val == "1" || val == "sim"
}
