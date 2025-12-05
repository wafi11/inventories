package main

type Inventories struct {
	Code string `json:"product_code"`
	Name string `json:"product_name"`
	Qty  int    `json:"qty"`
}
