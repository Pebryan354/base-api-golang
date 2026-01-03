package services

import (
	"base-api-golang/models"
	"base-api-golang/repositories"
	"base-api-golang/utils"

	"gorm.io/gorm"
)

type UserService interface {
	GetAllUsers(page, pageSize int) ([]models.User, utils.Pagination, error)
	GetUserByID(id uint) (models.User, error)
}

type userService struct {
	repository repositories.UserRepository
	db         *gorm.DB // Dibutuhkan untuk helper CalculatePagination
}

func NewUserService(repository repositories.UserRepository, db *gorm.DB) UserService {
	return &userService{repository, db}
}

func (s *userService) GetAllUsers(page, pageSize int) ([]models.User, utils.Pagination, error) {
	var users []models.User

	// 1. Eksekusi query dengan pagination scope
	// Kita asumsikan fungsi Paginate ada di repository atau utils
	query := s.db.Scopes(repositories.Paginate(page, pageSize)).Find(&users)
	if query.Error != nil {
		return nil, utils.Pagination{}, query.Error
	}

	// 2. Hitung metadata pagination
	pagination := repositories.CalculatePagination(s.db, page, pageSize, &models.User{})

	return users, pagination, nil
}

func (s *userService) GetUserByID(id uint) (models.User, error) {
	user, err := s.repository.FindByID(id)
	return user, err
}
