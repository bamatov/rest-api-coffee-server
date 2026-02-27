package main

type Drink struct {
	ID               int     `json:"id"`
	Name             string  `json:"name"`
	Price            float64 `json:"price"`
	InStock          bool    `json:"in_stock"`
	ContainsCaffeine bool    `json:"contains_caffeine"`
	Volume           float64 `json:"volume"`
	Description      string  `json:"description"`
}

type listOfAllDrinksResponse struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type drinksAvailable struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Price   float64 `json:"price"`
	InStock bool    `json:"in_stock"`
}
