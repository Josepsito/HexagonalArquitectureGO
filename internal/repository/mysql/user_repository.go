package mysql

import (
	"github.com/Josepsito/HexagonalArquitectureGO/internal/domain"
	"gorm.io/gorm"
)

type UserRepository struct{
	db *gorm.DB
}

func CreateUserRepository (db *gorm.DB) *UserRepository{
	return &UserRepository{db: db}
}

func (repo *UserRepository) SaveUser(user *domain.User) error{
	if err := repo.db.Create(&user).Error; err != nil {
		return err
	}
	return nil
}

func (repo *UserRepository) GetAllUsers() ([]domain.User,error){
	var users []domain.User
	if err := repo.db.Find(&users).Error; err != nil {
		return nil,err
	}
	return users,nil
}