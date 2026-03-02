package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var drinks = []Drink{}

func main() {
	r := gin.Default()
	r.GET("/list_drinks", GetListOfAllDrinks)
	r.GET("/list_drinks/:id", GetInfoDrink)
	r.POST("/list_drinks", newDrink)
	r.DELETE("/list_drinks/:id", drinkDelete)
	r.PATCH("/list_drinks/:id", updateDrink)

	r.Run(":8080")
}

//удалить напиток по id
func drinkDelete(c *gin.Context) {

	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный формат ID",
		})
		return
	}

	index := -1
	for i, drink := range drinks {
		if drink.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Напиток не найден",
		})
		return
	}

	drinks = append(drinks[:index], drinks[index+1:]...)

	c.JSON(http.StatusOK, gin.H{
		"message": "Напиток успешно удален",
		"id":      id,
	})
}

func updateDrink(c *gin.Context) {
	id := c.Param("id")

	var existingDrink *Drink

	for i, drink := range drinks {

		if fmt.Sprint(drink.ID) == id {
			existingDrink = &drinks[i]
			break
		}
	}

	if existingDrink == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Напиток не найден",
		})
		return
	}

	var updateData struct {
		Name        *string  `json:"name"`
		Description *string  `json:"description"`
		Price       *float64 `json:"price"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Неверные данные",
			"details": err.Error(),
		})
		return
	}

	if updateData.Name != nil {
		existingDrink.Name = *updateData.Name
	}
	if updateData.Description != nil {
		existingDrink.Description = *updateData.Description
	}
	if updateData.Price != nil {
		existingDrink.Price = *updateData.Price
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Напиток успешно обновлен",
		"drink":   existingDrink,
	})
}

// добавить напиток
func newDrink(c *gin.Context) {
	var newdrink Drink

	if err := c.ShouldBindJSON(&newdrink); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неверный формат данных: " + err.Error(),
		})
		return
	}

	if len(drinks) > 0 {
		newdrink.ID = drinks[len(drinks)-1].ID + 1
	} else {
		newdrink.ID = 1
	}

	drinks = append(drinks, newdrink)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Напиток успешно добавлен",
		"drink":   newdrink,
	})
}

// показать напиок по id
func GetDrinkByID(id int) (*Drink, error) {
	for i := range drinks {
		if drinks[i].ID == id {
			return &drinks[i], nil
		}
	}
	return nil, errors.New("drink not found")
}

func GetInfoDrink(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "неверный id",
		})
		return
	}

	drink, err := GetDrinkByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "напиток не найден",
		})
		return
	}

	c.JSON(http.StatusOK, drink)
}

// показать список напитков
func GetListOfAllDrinks(c *gin.Context) {
	// создать объект ответа (слайс типа ответа! потому что объектов будет несколько)
	var listDrink []listDrinks
	for _, d := range drinks {
		item := listDrinks{
			ID:    d.ID,
			Name:  d.Name,
			Price: d.Price,
		}

		listDrink = append(listDrink, item)
	}

	// переложить из слайса drinks в объект ответа
	c.JSON(200, listDrink)
	// отдать в json ответ
}
