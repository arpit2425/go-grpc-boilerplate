package services

import (
	"errors"
	"sync"
)

type ProductService interface {
	CreateProduct(name string, price float64, quantity int64) (*Product, error)
	GetProductByName(name string) *Product
	GetAllProducts() []*Product
	UpdateQuantity(id int, name string, price float64, quantity int64) error
	CheckQuantity(id int, quantity int64) bool
}
type Product struct {
	Name     string
	Price    float64
	Quantity int64
	Id       int
}
type productService struct {
	Products []*Product
	mu       *sync.Mutex
	Id       int
}

func NewProductService() *productService {
	return &productService{
		Products: make([]*Product, 0),
		mu:       &sync.Mutex{},
		Id:       1,
	}
}
func (ps *productService) CreateProduct(name string, price float64, quantity int64) (*Product, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if price <= 0 {
		return nil, errors.New("price must be greater than zero")
	}
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than zero")
	}
	ps.mu.Lock()
	defer ps.mu.Unlock()
	// p1 := ps.GetProductByName(name)
	// if p1 != nil {
	// 	return nil, errors.New("product already exists")
	// }

	product := Product{
		Name:     name,
		Price:    price,
		Quantity: quantity,
		Id:       ps.Id,
	}
	ps.Products = append(ps.Products, &product)
	ps.Id++
	return &product, nil
}
func (ps *productService) GetProductByName(name string) *Product {
	for _, product := range ps.Products {
		if product.Name == name {
			return product
		}
	}
	return nil
}
func (ps *productService) GetProductById(id int) *Product {
	for _, product := range ps.Products {
		if product.Id == id {
			return product
		}
	}
	return nil
}
func (ps *productService) GetAllProducts() []*Product {
	return ps.Products
}
func (ps *productService) UpdateQuantity(id int, name string, price float64, quantity int64) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if quantity <= 0 {
		isValid := ps.CheckQuantity(id, quantity)
		if !isValid {
			return errors.New("insufficent quantity")
		}
	} else {
		product := ps.GetProductById(id)
		if product == nil {
			return errors.New("product not found")
		}
		if name != "" {
			product.Name = name
		}
		if price > 0 {
			product.Price = price
		}
		product.Quantity += quantity
	}

	return nil

}
func (ps *productService) CheckQuantity(id int, quantity int64) bool {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	product := ps.GetProductById(id)
	if product == nil {
		return false
	}
	if product.Quantity >= quantity{
		return true
	}else{
		return false
	}
}
