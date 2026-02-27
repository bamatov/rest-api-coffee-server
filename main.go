package main

import "github.com/gin-gonic/gin"

var drinks Drink

func main() {
	r := gin.Default()
	r.GET("list_drincs", GetListOfAllDrinks)
	r.GET("list_drincs/:id")

	r.Run(":8080")
}

func GetListOfAllDrinks(c *gin.Context) {

	// создать объект ответа (слайс типа ответа! потому что объектов будет несколько)
	var listDrinc listOfAllDrinksResponse
	listDrinc.ID = drinks.ID
	listDrinc.Name = drinks.Name
	listDrinc.Price = drinks.Price
	// переложить из слайса drinks в объект ответа
	c.JSON(200, listDrinc)
	// отдать в json ответ
}
