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
	var validProducts []models.Product
	var updateFlags []bool
	var categoriesToCreate []string
	allRows := rows[1:]

	for i, row := range allRows {
		linha := i + 2 // Linha no Excel (começando em 1 + header)
		var produto models.Product
		var idParsed uint64
		var rowHasError bool

		title := safeGet(row, colMap, "title")
		sku := safeGet(row, colMap, "sku")
		status := safeGet(row, colMap, "status")
		productType := safeGet(row, colMap, "producttype")
		price := safeFloat(row, colMap, "price")
		description := safeGet(row, colMap, "description")
		categoriaNomes := safeGet(row, colMap, "Categorias")

		// ================= VALIDAÇÕES OBRIGATÓRIAS =================
		// Campos obrigatórios para todos os produtos
		if title == "" {
			addFieldError(result, linha, "title", "Título obrigatório", title, sku)
			rowHasError = true
		}

		if sku == "" {
			addFieldError(result, linha, "sku", "SKU obrigatório", title, sku)
			rowHasError = true
		}

		if description == "" {
			addFieldError(result, linha, "description", "Descrição obrigatória", title, sku)
			rowHasError = true
		}

		if price <= 0 {
			addFieldError(result, linha, "price", "Preço deve ser maior que zero", title, sku)
			rowHasError = true
		}

		// Validação do tipo de produto
		if productType == "" {
			addFieldError(result, linha, "producttype", "Tipo de produto obrigatório", title, sku)
			rowHasError = true
		} else if productType != "fisical" && productType != "digital" {
			addFieldError(result, linha, "producttype", "Tipo de produto inválido (use 'fisical' ou 'digital')", title, sku)
			rowHasError = true
		}

		if status == "" {
			addFieldError(result, linha, "status", "Status obrigatório", title, sku)
			rowHasError = true
		}

		if categoriaNomes == "" {
			addFieldError(result, linha, "Categorias", "Categorias são obrigatórias", title, sku)
			rowHasError = true
		}

		// ================= VALIDAÇÕES PARA PRODUTOS FÍSICOS =================
		if productType == "fisical" {
			weight := safeFloat(row, colMap, "weight")
			width := safeFloat(row, colMap, "width")
			height := safeFloat(row, colMap, "height")
			depth := safeFloat(row, colMap, "depth")

			// Dimensões obrigatórias e positivas
			if weight <= 0 {
				addFieldError(result, linha, "weight", "Peso obrigatório para produtos físicos", title, sku)
				rowHasError = true
			}

			if width <= 0 {
				addFieldError(result, linha, "width", "Largura obrigatória para produtos físicos", title, sku)
				rowHasError = true
			}

			if height <= 0 {
				addFieldError(result, linha, "height", "Altura obrigatória para produtos físicos", title, sku)
				rowHasError = true
			}

			if depth <= 0 {
				addFieldError(result, linha, "depth", "Profundidade obrigatória para produtos físicos", title, sku)
				rowHasError = true
			}
		}

		// Verificação de ID existente
		hasID := false
		if col, ok := colMap["id"]; ok && col < len(row) && row[col] != "" {
			idParsed, err = strconv.ParseUint(row[col], 10, 64)
			if err != nil {
				addFieldError(result, linha, "ID", "Formato inválido para ID", title, sku)
				rowHasError = true
			} else {
				produto.ID = uint(idParsed)
				hasID = true
			}
		}

		if hasID {
			if !overwrite {
				addFieldError(result, linha, "ID", "Produto com ID encontrado, mas a opção 'Alterar produtos já existentes' está desativada", title, sku)
				rowHasError = true
			} else {
				existing, err := uc.ProductRepo.FindByID(produto.ID)
				if err != nil || existing == nil {
					addFieldError(result, linha, "ID", "Produto não encontrado para atualização", title, sku)
					rowHasError = true
				} else {
					isOwner, _ := uc.ProductRepo.CheckCompanyOwnership(produto.ID, companyID)
					if !isOwner {
						addFieldError(result, linha, "ID", "Produto não pertence à empresa", title, sku)
						rowHasError = true
					}
				}
			}
		} else {
			existing, _ := uc.ProductRepo.FindBySKU(sku)
			if existing != nil {
				addFieldError(result, linha, "sku", "Produto já existe. Para atualizar, use o ID.", title, sku)
				rowHasError = true
			}
		}

		// Se houve erro, pula para o próximo
		if rowHasError {
			continue
		}

		// Preenche os dados do produto
		produto.Title = title
		produto.SKU = sku
		produto.Status = status
		produto.ProductType = productType
		produto.Vendor = safeGet(row, colMap, "vendor")
		produto.Barcode = safeGet(row, colMap, "barcode")
		produto.Description = description
		produto.ShowInStore = safeBool(row, colMap, "show_in_store")
		produto.FreeShipping = safeBool(row, colMap, "free_shipping")
		produto.Price = price
		produto.Discount = safeFloat(row, colMap, "discount")
		produto.CompareAtPrice = safeFloat(row, colMap, "compareatprice")
		produto.Weight = safeFloat(row, colMap, "weight")
		produto.Width = safeFloat(row, colMap, "width")
		produto.Height = safeFloat(row, colMap, "height")
		produto.Depth = safeFloat(row, colMap, "depth")
		produto.UpdatedAt = time.Now()
		produto.SEO = &models.ProductSEO{
			MetaTitle:       safeGet(row, colMap, "MetaTitle"),
			MetaDescription: safeGet(row, colMap, "MetaDescription"),
			Slug:            safeGet(row, colMap, "slug"),
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}

		// Processa categorias
		names := splitCategories(categoriaNomes)
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if _, exists := categorySet[name]; !exists {
				categoriesToCreate = append(categoriesToCreate, name)
				categorySet[name] = struct{}{}
			}
		}

		// Processa imagem (não obrigatória)
		imageURL := safeGet(row, colMap, "imageurl")
		if imageURL != "" && !strings.HasPrefix(imageURL, "http") {
			addFieldError(result, linha, "imageurl", "URL da imagem inválida", title, sku)
		} else if imageURL != "" {
			cdnURL, err := uploadImageFromURL(imageURL)
			if err == nil {
				produto.Images = &[]models.ProductImage{{URL: cdnURL, AltText: produto.Title, SortOrder: 0}}
				result.ImagesUploaded++
			} else {
				result.ImagesMissing++
			}
		}

		validProducts = append(validProducts, produto)
		updateFlags = append(updateFlags, hasID)
	}

	if len(result.Errors) > 0 {
		return result, fmt.Errorf("erros encontrados na importação. Nenhum dado foi persistido")
	}

	// Cria categorias que não existem
	createdCategories := make(map[string]*category.Category)
	for _, name := range categoriesToCreate {
		cat, err := uc.CategoryRepo.FindByName(name)
		if err != nil {
			return result, fmt.Errorf("erro ao buscar categoria '%s': %w", name, err)
		}
		if cat == nil {
			created, err := uc.CategoryRepo.CreateCategory(name)
			if err != nil {
				return result, fmt.Errorf("erro criando categoria '%s': %w", name, err)
			}
			createdCategories[name] = created
			result.NewCategories = append(result.NewCategories, name)
		} else {
			createdCategories[name] = cat
		}
	}

	// Associa categorias aos produtos
	for i := range validProducts {
		produto := &validProducts[i]
		categoriaNomes := safeGet(allRows[i], colMap, "Categorias")
		names := splitCategories(categoriaNomes)

		var finalCats []category.Category
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if cat, ok := createdCategories[name]; ok {
				finalCats = append(finalCats, *cat)
			} else {
				cat, _ := uc.CategoryRepo.FindByName(name)
				if cat != nil {
					finalCats = append(finalCats, *cat)
				}
			}
		}
		produto.Categories = &finalCats
	}

	// Salva os produtos
	for i, produto := range validProducts {
		if updateFlags[i] {
			existing, _ := uc.ProductRepo.FindByID(produto.ID)
			produto.CreatedAt = existing.CreatedAt
			changes := compareProducts(existing, &produto)
			if err := uc.ProductRepo.Update(&produto); err != nil {
				addFieldError(result, i+2, "ID", fmt.Sprintf("Erro ao atualizar: %v", err), produto.Title, produto.SKU)
			} else {
				result.Updated++
				result.UpdatedDetails = append(result.UpdatedDetails, ProductUpdateDetail{ID: produto.ID, Changes: changes})
			}
		} else {
			produto.CreatedAt = time.Now()
			if err := uc.ProductRepo.Create(&produto); err != nil {
				addFieldError(result, i+2, "title", fmt.Sprintf("Erro ao criar produto: %v", err), produto.Title, produto.SKU)
			} else {
				if err := uc.ProductRepo.LinkProductToCompany(produto.ID, companyID); err != nil {
					addFieldError(result, i+2, "ID", fmt.Sprintf("Erro ao vincular produto à empresa: %v", err), produto.Title, produto.SKU)
					continue
				}
				result.Inserted++
				result.InsertedTitles = append(result.InsertedTitles, produto.Title)
			}
		}
	}

	return result, nil
}

func splitCategories(input string) []string {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	names := strings.Split(input, ",")
	var result []string
	for _, name := range names {
		trimmed := strings.TrimSpace(name)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func compareProducts(old, new *models.Product) map[string][2]string {
	changes := make(map[string][2]string)
	if old.Title != new.Title {
		changes["title"] = [2]string{old.Title, new.Title}
	}
	if old.SKU != new.SKU {
		changes["sku"] = [2]string{old.SKU, new.SKU}
	}
	if old.Status != new.Status {
		changes["status"] = [2]string{old.Status, new.Status}
	}
	if old.ProductType != new.ProductType {
		changes["producttype"] = [2]string{old.ProductType, new.ProductType}
	}
	if old.Price != new.Price {
		changes["price"] = [2]string{fmt.Sprintf("%.2f", old.Price), fmt.Sprintf("%.2f", new.Price)}
	}
	if old.Discount != new.Discount {
		changes["discount"] = [2]string{fmt.Sprintf("%.2f", old.Discount), fmt.Sprintf("%.2f", new.Discount)}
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
