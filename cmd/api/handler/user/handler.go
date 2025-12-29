package handler

import (
	"github.com/Josepsito/HexagonalArquitectureGO/internal/domain"
	ports "github.com/Josepsito/HexagonalArquitectureGO/internal/ports/user"
	services "github.com/Josepsito/HexagonalArquitectureGO/internal/services/user"
	"github.com/gin-gonic/gin"
)

type Handler struct{
	UserService ports.UserService
}

func UserHandler(service services.UserService) *Handler{
	return &Handler{UserService: service}
}

func (h Handler) CreateUser () gin.HandlerFunc{
	return func(ginContext *gin.Context) {
		var user domain.User

		if err := ginContext.ShouldBindJSON(&user); err != nil {
			ginContext.JSON(400, gin.H{
				"error": "Error al convertir de JSON a Usuario",
			})
			return
		}
	
		if err := h.UserService.CrearNuevoUser(&user); err != nil {
			ginContext.JSON(500, gin.H{
				"message": "No se pudo guardar el usuario",
				"error": err.Error(),
			})
			return
		}
	
		ginContext.JSON(201, user)
	}
}

func (h Handler) GetAllUsers () gin.HandlerFunc{
	
	return func(ginContext *gin.Context) {

		users,err := h.UserService.ObtenerTodosLosUsuarios()

		if  err != nil {
			ginContext.JSON(500, gin.H{
				"message": err.Error(),
			})
			return
		}

		ginContext.JSON(200, users)

	}
}
