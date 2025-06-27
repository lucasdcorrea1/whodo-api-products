package repository

import category "gitlab.com/whodo-projects/saas/whodo-api-categories/shared/models"

type CategoryRepository interface {
	FindByName(name string) (*category.Category, error)
	CreateCategory(name string) (*category.Category, error)
}
