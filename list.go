package list

type listOfAllDrinks struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Price   float64 `json:"price"`
}

type informationAbouTheDrink struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Price   float64 `json:"price"`
	InStock bool    `json:"in_stock"`
	ContainsCaffeine bool `json:"contains_caffeine"`
	Volume float64 `json:"volume"`
	Description string `json:"description"`
}

type drinksAvailable struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Price   float64 `json:"price"`

}
