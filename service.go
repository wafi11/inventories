package main

import (
	"fmt"
	"sync"
)

type InvServices struct {
	mtx   sync.Mutex
	Stock []Inventories
}

func NewInvServices() *InvServices {
	return &InvServices{
		Stock: []Inventories{
			Inventories{
				Code: "MKS34",
				Name: "Mouse",
				Qty:  10,
			},
		},
	}
}

func (s *InvServices) AddStock(productCode, productName string, qty int) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()
	// checking if any product_code already exists add quantity
	for i := range s.Stock {
		if s.Stock[i].Code == productCode {
			s.Stock[i].Qty += qty
			return nil
		}
	}

	s.Stock = append(s.Stock, Inventories{
		Code: productCode,
		Name: productName,
		Qty:  qty,
	})

	return nil

}

func (s *InvServices) FindAll() []Inventories {
	fmt.Printf("data : %v\n", s.Stock)
	return s.Stock
}
