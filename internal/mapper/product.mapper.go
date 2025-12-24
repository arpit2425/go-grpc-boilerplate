package mapper

import (
	productpb "url/internal/proto/product/v1"
	"url/internal/services"
)

func ProductToProto(p *services.Product) *productpb.Product {
	if p == nil {
		return nil
	}
	return &productpb.Product{
		Name:     p.Name,
		Price:    p.Price,
		Quantity: p.Quantity,
		Id:       int64(p.Id),
	}
}

func ProductsToProto(products []*services.Product) []*productpb.Product {
	pb := make([]*productpb.Product, 0, len(products))
	for _, p := range products {
		pb = append(pb, ProductToProto(p))
	}
	return pb
}
