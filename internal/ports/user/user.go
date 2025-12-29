package ports

import "github.com/Josepsito/HexagonalArquitectureGO/internal/domain"

type UserRepository interface{
	SaveUser(user *domain.User) error
	GetAllUsers() ([]domain.User,error)
}

type UserService interface{
	CrearNuevoUser(user *domain.User) error
	ObtenerTodosLosUsuarios() ([]domain.User,error)
}