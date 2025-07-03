package usecases

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	category "gitlab.com/whodo-projects/saas/whodo-api-categories/shared/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/repository"
)

type ImportResult struct {
	Inserted       int
	Updated        int
	Errors         []FieldError
	InsertedTitles []string
	UpdatedDetails []ProductUpdateDetail
	NewCategories  []string
	ImagesUploaded int
	ImagesMissing  int
}

type ProductUpdateDetail struct {
	ID      uint                 `json:"id"`
	Changes map[string][2]string `json:"changes"`
}

type FieldError struct {
	Line         int    `json:"line"`
	Column       string `json:"column"`
	Message      string `json:"message"`
	ProductTitle string `json:"product_title,omitempty"`
	SKU          string `json:"sku,omitempty"`
}

type ImportProductsXLSXUseCase struct {
	ProductRepo  repository.ProductRepository
	CategoryRepo repository.CategoryRepository
}

func NewImportProductsXLSXUseCase(productRepo repository.ProductRepository, categoryRepo repository.CategoryRepository) *ImportProductsXLSXUseCase {
	return &ImportProductsXLSXUseCase{ProductRepo: productRepo, CategoryRepo: categoryRepo}
}

func (uc *ImportProductsXLSXUseCase) Execute(filePath string, companyID uint, overwrite bool) (*ImportResult, error) {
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
	categorySet := make(map[string]struct{})

	for i, row := range rows[1:] {
		linha := i
		var produto models.Product
		var idParsed uint64
		var imageURL string
		var rowHasError bool

		title := safeGet(row, colMap, "title")
		sku := safeGet(row, colMap, "sku")

		if col, ok := colMap["id"]; ok && col < len(row) && row[col] != "" {
			idParsed, err = strconv.ParseUint(row[col], 10, 64)
			if err == nil {
				produto.ID = uint(idParsed)
			} else {
				addFieldError(result, linha, "ID", "Formato inválido para ID", title, sku)
				rowHasError = true
			}
		}

		if title == "" {
			addFieldError(result, linha, "title", "Título obrigatório", title, sku)
			rowHasError = true
		}
		produto.Title = title

		if sku == "" {
			addFieldError(result, linha, "sku", "SKU não pode ser vazio", title, sku)
			rowHasError = true
		}
		produto.SKU = sku

		status := safeGet(row, colMap, "status")
		if status == "" {
			addFieldError(result, linha, "status", "Status não pode ser vazio", title, sku)
			rowHasError = true
		}
		produto.Status = status

		produto.ProductType = safeGet(row, colMap, "ProductType")
		produto.Vendor = safeGet(row, colMap, "vendor")
		produto.Barcode = safeGet(row, colMap, "barcode")
		produto.Description = safeGet(row, colMap, "description")
		produto.ShowInStore = safeBool(row, colMap, "show_in_store")
		produto.FreeShipping = safeBool(row, colMap, "free_shipping")
		produto.Price = safeFloat(row, colMap, "price")
		produto.Discount = safeFloat(row, colMap, "discount")
		produto.CompareAtPrice = safeFloat(row, colMap, "CompareAtPrice")
		produto.Weight = safeFloat(row, colMap, "weight")
		produto.Width = safeFloat(row, colMap, "width")
		produto.Height = safeFloat(row, colMap, "height")
		produto.Depth = safeFloat(row, colMap, "depth")
		produto.UpdatedAt = time.Now()

		if produto.Price <= 0 {
			addFieldError(result, linha, "price", "Preço deve ser maior que zero", title, sku)
			rowHasError = true
		}

		produto.SEO = &models.ProductSEO{
			MetaTitle:       safeGet(row, colMap, "MetaTitle"),
			MetaDescription: safeGet(row, colMap, "MetaDescription"),
			Slug:            safeGet(row, colMap, "slug"),
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}

		categoriaNomes := safeGet(row, colMap, "Categorias")
		if categoriaNomes == "" {
			addFieldError(result, linha, "Categorias", "Categorias são obrigatórias", title, sku)
			rowHasError = true
		} else {
			names := strings.Split(categoriaNomes, ",")
			var finalCats []category.Category
			for _, raw := range names {
				name := strings.TrimSpace(raw)
				cat, err := uc.CategoryRepo.FindByName(name)
				if err != nil {
					addFieldError(result, linha, "Categorias", fmt.Sprintf("Erro ao buscar categoria '%s': %v", name, err), title, sku)
					rowHasError = true
					continue
				}
				if cat == nil {
					created, err := uc.CategoryRepo.CreateCategory(name)
					if err != nil {
						addFieldError(result, linha, "Categorias", fmt.Sprintf("Erro criando categoria '%s': %v", name, err), title, sku)
						rowHasError = true
						continue
					}
					finalCats = append(finalCats, *created)
					if _, exists := categorySet[name]; !exists {
						result.NewCategories = append(result.NewCategories, name)
						categorySet[name] = struct{}{}
					}
				} else {
					finalCats = append(finalCats, *cat)
				}
			}
			produto.Categories = &finalCats
		}

		imageURL = safeGet(row, colMap, "imageurl")
		if imageURL != "" && !strings.HasPrefix(imageURL, "http") {
			addFieldError(result, linha, "imageurl", "URL da imagem inválida", title, sku)
			rowHasError = true
		} else if imageURL != "" {
			cdnURL, err := uploadImageFromURL(imageURL)
			if err == nil {
				produto.Images = &[]models.ProductImage{{URL: cdnURL, AltText: produto.Title, SortOrder: 0}}
				result.ImagesUploaded++
			} else {
				result.ImagesMissing++
			}
		}

		if rowHasError {
			continue
		}

		if produto.ID > 0 {
			existing, err := uc.ProductRepo.FindByID(produto.ID)
			if err == nil && existing != nil {
				isOwner, err := uc.ProductRepo.CheckCompanyOwnership(produto.ID, companyID)
				if err != nil || !isOwner {
					addFieldError(result, linha, "ID", "Produto não pertence à empresa", title, sku)
					continue
				}
				if overwrite {
					produto.CreatedAt = existing.CreatedAt
					changes := compareProducts(existing, &produto)
					if err := uc.ProductRepo.Update(&produto); err != nil {
						addFieldError(result, linha, "ID", fmt.Sprintf("Erro ao atualizar: %v", err), title, sku)
					} else {
						result.Updated++
						result.UpdatedDetails = append(result.UpdatedDetails, ProductUpdateDetail{ID: produto.ID, Changes: changes})
					}
				} else {
					addFieldError(result, linha, "ID", "Produto já existe e overwrite está desativado", title, sku)
				}
			} else {
				addFieldError(result, linha, "ID", "Produto não encontrado para modificação", title, sku)
			}
		} else {
			produto.CreatedAt = time.Now()
			if err := uc.ProductRepo.Create(&produto); err != nil {
				addFieldError(result, linha, "title", fmt.Sprintf("Erro ao criar produto: %v", err), title, sku)
			} else {
				if err := uc.ProductRepo.LinkProductToCompany(produto.ID, companyID); err != nil {
					addFieldError(result, linha, "ID", fmt.Sprintf("Erro ao vincular produto à empresa: %v", err), title, sku)
					continue
				}
				result.Inserted++
				result.InsertedTitles = append(result.InsertedTitles, title)
			}
		}
	}

	return result, nil
}

func compareProducts(old, new *models.Product) map[string][2]string {
	changes := make(map[string][2]string)
	if old.Title != new.Title {
		changes["title"] = [2]string{old.Title, new.Title}
	}
	return changes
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
	val := strings.ToLower(strings.Trim(safeGet(row, colMap, key), " \""))
	switch val {
	case "true", "1", "sim":
		return true
	case "false", "0", "não", "nao":
		return false
	default:
		return false
	}
}

func uploadImageFromURL(imageURL string) (string, error) {
	resp, err := http.Get(imageURL)
	if err != nil {
		return "", fmt.Errorf("erro ao baixar imagem: %w", err)
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filepath.Base(imageURL))
	if err != nil {
		return "", err
	}

	if _, err := io.Copy(part, resp.Body); err != nil {
		return "", err
	}

	writer.Close()

	req, err := http.NewRequest("POST", "https://cdn.api.whodo.com.br/api/v1/upload/image", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("upload falhou com status %d", res.StatusCode)
	}

	var response struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		return "", err
	}

	return response.URL, nil
}

func addFieldError(result *ImportResult, line int, column, message, title, sku string) {
	result.Errors = append(result.Errors, FieldError{
		Line:         line,
		Column:       column,
		Message:      message,
		ProductTitle: title,
		SKU:          sku,
	})
}
