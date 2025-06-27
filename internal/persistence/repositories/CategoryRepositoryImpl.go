package repositories

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	category "gitlab.com/whodo-projects/saas/whodo-api-categories/shared/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/repository"
)

type CategoryRepositoryImpl struct {
	apiURL string
}

func NewCategoryRepository() repository.CategoryRepository {
	return &CategoryRepositoryImpl{
		apiURL: "https://category.api.whodo.com.br/api/v1/category",
	}
}

func (r *CategoryRepositoryImpl) FindByName(name string) (*category.Category, error) {
	resp, err := http.Get(r.apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erro ao buscar categorias: status %d", resp.StatusCode)
	}

	var categories []category.Category
	if err := json.NewDecoder(resp.Body).Decode(&categories); err != nil {
		return nil, err
	}

	for _, c := range categories {
		if c.Name == name {
			return &c, nil
		}
	}
	return nil, nil // Não achou
}

func (r *CategoryRepositoryImpl) CreateCategory(name string) (*category.Category, error) {
	payload := map[string]interface{}{
		"name":      name,
		"slug":      name, // slug = nome direto, conforme sua instrução
		"parent_id": nil,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(r.apiURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("falha ao criar categoria: status %d", resp.StatusCode)
	}

	var created category.Category
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return nil, err
	}

	return &created, nil
}
