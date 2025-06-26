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

func (uc *ImportProductsXLSXUseCase) Execute(filePath string, companyID uint, overwrite bool) (*ImportResult, error) {
	fmt.Println("Iniciando importação de produtos XLSX...")

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		fmt.Println("Erro ao abrir planilha:", err)
		return nil, err
	}

	rows, err := f.GetRows("Produtos")
	if err != nil {
		fmt.Println("Erro ao ler aba 'Produtos':", err)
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
	fmt.Println("Colunas identificadas:", colMap)

	result := &ImportResult{}

	for i, row := range rows[1:] {
		fmt.Println("Processando linha", i+2)

		var produto models.Product
		var idParsed uint64

		if col, ok := colMap["id"]; ok && col < len(row) && row[col] != "" {
			idParsed, err = strconv.ParseUint(row[col], 10, 64)
			if err == nil {
				produto.ID = uint(idParsed)
			}
		}

		produto.Title = safeGet(row, colMap, "title")
		produto.SKU = safeGet(row, colMap, "sku")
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

		imageURL := safeGet(row, colMap, "imageurl")
		if imageURL != "" && strings.HasPrefix(imageURL, "http") {
			fmt.Println("Fazendo upload da imagem da linha", i+2, "URL:", imageURL)
			cdnURL, err := uploadImageFromURL(imageURL)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("Erro ao processar imagem linha %d: %v", i+2, err))
			} else {
				produto.Images = &[]models.ProductImage{
					{
						URL:       cdnURL,
						AltText:   produto.Title,
						SortOrder: 0,
					},
				}
			}
		}

		if produto.ID > 0 {
			existing, err := uc.ProductRepo.FindByID(produto.ID)
			if err == nil && existing != nil {
				isOwner, err := uc.ProductRepo.CheckCompanyOwnership(produto.ID, companyID)
				if err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("Erro ao verificar vínculo da linha %d: %v", i+2, err))
					continue
				}
				if !isOwner {
					result.Errors = append(result.Errors, fmt.Sprintf("Produto da linha %d não pertence à sua empresa", i+2))
					continue
				}

				if overwrite {
					produto.CreatedAt = existing.CreatedAt
					if err := uc.ProductRepo.Update(&produto); err != nil {
						result.Errors = append(result.Errors, fmt.Sprintf("Erro ao atualizar linha %d: %v", i+2, err))
					} else {
						result.Updated++
					}
				} else {
					result.Errors = append(result.Errors, fmt.Sprintf("Produto na linha %d já existe e 'overwrite' está desativado", i+2))
				}
			} else {
				result.Errors = append(result.Errors, fmt.Sprintf("ID não encontrado na linha %d", i+2))
			}
		} else {
			produto.CreatedAt = time.Now()

			if err := uc.ProductRepo.Create(&produto); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("Erro ao inserir linha %d: %v", i+2, err))
			} else {
				if err := uc.ProductRepo.LinkProductToCompany(produto.ID, companyID); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("Erro ao vincular produto à empresa na linha %d: %v", i+2, err))
					continue
				}
				result.Inserted++
			}
		}
	}

	fmt.Println("Importação finalizada. Inseridos:", result.Inserted, "Atualizados:", result.Updated, "Erros:", len(result.Errors))
	return result, nil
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

	req, err := http.NewRequest("POST", "http://localhost:8041/api/v1/upload/image", &buf)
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
