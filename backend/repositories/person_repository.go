package repositories

import (
	"person-management.com/person-management/models"

	"gorm.io/gorm"
)

type PersonRepository struct {
	database *gorm.DB
}

func NewPersonRepository(database *gorm.DB) *PersonRepository {
	return &PersonRepository{database: database}
}

func (repository *PersonRepository) Create(person *models.Person) error {
	return repository.database.Create(person).Error
}

func (repository *PersonRepository) FindPage(page, pageSize int) ([]models.Person, int64, error) {
	var persons []models.Person
	var total int64

	offset := (page - 1) * pageSize

	if err := repository.database.Model(&models.Person{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := repository.database.
		Order("id asc").
		Offset(offset).
		Limit(pageSize).
		Find(&persons).Error

	return persons, total, err
}

func (repository *PersonRepository) FindByID(id uint) (*models.Person, error) {
	var person models.Person
	err := repository.database.First(&person, id).Error
	if err != nil {
		return nil, err
	}
	return &person, nil
}
