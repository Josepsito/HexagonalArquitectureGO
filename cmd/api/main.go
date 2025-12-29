package main

import (
	handler "github.com/Josepsito/HexagonalArquitectureGO/cmd/api/handler/user"
	services "github.com/Josepsito/HexagonalArquitectureGO/internal/services/user"
	repository "github.com/Josepsito/HexagonalArquitectureGO/internal/repository/mysql"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)


func main() {

	c := gin.Default()
	db, err := gorm.Open(mysql.Open("root:root@tcp(localhost:3306)/test?parseTime=true"), &gorm.Config{})

	if err != nil {
		panic("Ha ocurrido un error: " + err.Error())
	}


	
    userRepo := repository.CreateUserRepository(db)

    userService := services.NewUserService(userRepo)

    userHandler := handler.UserHandler(*userService)


	c.GET("/", userHandler.GetAllUsers())

	c.POST("/", userHandler.CreateUser());

	c.Run(":8080")

}
