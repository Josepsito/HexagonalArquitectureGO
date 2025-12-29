package services

import (
	"github.com/Josepsito/HexagonalArquitectureGO/internal/domain"
	repository "github.com/Josepsito/HexagonalArquitectureGO/internal/repository/mysql"
)

type UserService struct{
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (userService UserService) CrearNuevoUser(user *domain.User) error{
	return userService.repo.SaveUser(user)
}

func (userService UserService) ObtenerTodosLosUsuarios() ([]domain.User,error){
	return userService.repo.GetAllUsers()
}