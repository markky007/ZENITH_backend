package product

import (
	"encoding/json"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Service interface {
	CreateCategory(req CreateCategoryRequest) (*Category, error)
	CreateProduct(req CreateProductRequest) (*Product, error)
	GetAllProducts() ([]Product, error)
	GetProductByID(id uuid.UUID) (*Product, error)
}

type productService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &productService{repo: repo}
}

func (s *productService) CreateCategory(req CreateCategoryRequest) (*Category, error) {
	cat := &Category{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
	}
	err := s.repo.CreateCategory(cat)
	if err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *productService) CreateProduct(req CreateProductRequest) (*Product, error) {
	// Convert map to datatypes.JSON
	mediaBytes, err := json.Marshal(req.MediaMetadata)
	if err != nil {
		return nil, err
	}

	var variants []ProductVariant
	for _, v := range req.Variants {
		variants = append(variants, ProductVariant{
			ID:       uuid.New(),
			SKU:      v.SKU,
			Color:    v.Color,
			Size:     v.Size,
			Material: v.Material,
			Price:    v.Price,
			Stock:    v.Stock,
			Version:  1,
		})
	}

	prod := &Product{
		ID:            uuid.New(),
		CategoryID:    req.CategoryID,
		Title:         req.Title,
		Description:   req.Description,
		MediaMetadata: datatypes.JSON(mediaBytes),
		Variants:      variants,
	}

	err = s.repo.CreateProduct(prod)
	if err != nil {
		return nil, err
	}
	return prod, nil
}

func (s *productService) GetAllProducts() ([]Product, error) {
	return s.repo.FindAllProducts()
}

func (s *productService) GetProductByID(id uuid.UUID) (*Product, error) {
	return s.repo.FindProductByID(id)
}

