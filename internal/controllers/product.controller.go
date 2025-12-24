package controllers

import (
	"context"
	"fmt"
	"url/internal/mapper"
	productpb "url/internal/proto/product/v1"
	"url/internal/services"

	"connectrpc.com/connect"
)

type ProductController struct {
	service services.ProductService
}

func NewProductController(service services.ProductService) *ProductController {
	return &ProductController{service: service}
}

func (c *ProductController) CreateProduct(
	ctx context.Context,
	req *connect.Request[productpb.CreateProductRequest],
) (*connect.Response[productpb.CreateProductResponse], error) {
	productReq := req.Msg.Product
	product, err := c.service.CreateProduct(productReq.Name, productReq.Price, productReq.Quantity)

	if err != nil {
		return &connect.Response[productpb.CreateProductResponse]{
			Msg: &productpb.CreateProductResponse{},
		}, err
	}
	return &connect.Response[productpb.CreateProductResponse]{
		Msg: &productpb.CreateProductResponse{
			Name:  product.Name,
			Price: product.Price,
		},
	}, nil

}

func (c *ProductController) ListProduct(ctx context.Context,
	req *connect.Request[productpb.ListProductRequest]) (*connect.Response[productpb.ListProductResponse], error) {
	products := c.service.GetAllProducts()

	return &connect.Response[productpb.ListProductResponse]{
		Msg: &productpb.ListProductResponse{
			Products: mapper.ProductsToProto(products),
		},
	}, nil

}
func (c *ProductController) UpdateProduct(ctx context.Context,
	req *connect.Request[productpb.UpdateProductRequest]) (*connect.Response[productpb.UpdateProductResponse], error) {
	err := c.service.UpdateQuantity(int(req.Msg.Id), *req.Msg.Name, *req.Msg.Price, *req.Msg.Quantity)
	if err != nil {
		return &connect.Response[productpb.UpdateProductResponse]{
			Msg: &productpb.UpdateProductResponse{},
		}, err
	}
	return &connect.Response[productpb.UpdateProductResponse]{
		Msg: &productpb.UpdateProductResponse{
			Price: *req.Msg.Price,
			Name:  *req.Msg.Name,
		},
	}, nil

}
func (c *ProductController) CheckQuantity(ctx context.Context, req *connect.Request[productpb.CheckQuantityRequest]) (*connect.Response[productpb.CheckQuantityResponse], error) {
	var isValid bool = false
	isValid = c.service.CheckQuantity(int(req.Msg.Id), req.Msg.Quantity)
	fmt.Println("isValid", isValid)
	return &connect.Response[productpb.CheckQuantityResponse]{
		Msg: &productpb.CheckQuantityResponse{
			IsAvailable: &isValid,
		},
	}, nil

}
