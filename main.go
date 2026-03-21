package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/hachahine/go_api/database"
	"github.com/hachahine/go_api/controller"
	"github.com/hachahine/go_api/service"
)

// damn, coding in go its really fun
func main(){
	db, err := database.InitDb()
	if err != nil{
		panic(err)
	}
	defer database.CloseDb(db)

	database.Migrate(db)
	fmt.Println("migrations done")

	router := gin.Default()
	ps := service.NewProductService(db)
	pc := controller.NewProductController(ps)
	pc.RegisterRoutes(router)

	router.Run(":8080")
}
