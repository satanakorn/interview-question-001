package services

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"person-management.com/person-management/models"
	"person-management.com/person-management/repositories"
)

type PersonService struct {
	personRepository *repositories.PersonRepository
}

func NewPersonService(personRepository *repositories.PersonRepository) *PersonService {
	return &PersonService{personRepository: personRepository}
}

func (service *PersonService) GetAll(page, pageSize int) (*models.PersonListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	persons, total, err := service.personRepository.FindPage(page, pageSize)
	if err != nil {
		return nil, err
	}

	for index := range persons {
		persons[index].Age = calculateAge(persons[index].BirthDate)
	}

	return &models.PersonListResponse{
		Items:    persons,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (service *PersonService) GetByID(id uint) (*models.Person, error) {
	person, err := service.personRepository.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPersonNotFound
		}
		return nil, err
	}

	person.Age = calculateAge(person.BirthDate)
	return person, nil
}

func (service *PersonService) Create(input models.CreatePersonInput) (*models.Person, error) {
	birthDate, err := time.Parse("2006-01-02", input.BirthDate)
	if err != nil {
		return nil, errors.New("birthDate ต้องเป็นรูปแบบ YYYY-MM-DD")
	}

	person := &models.Person{
		FirstName: input.FirstName,
		LastName:  input.LastName,
		BirthDate: birthDate,
		Address:   input.Address,
	}

	if err := service.personRepository.Create(person); err != nil {
		return nil, err
	}

	person.Age = calculateAge(person.BirthDate)
	return person, nil
}

func calculateAge(birthDate time.Time) int {
	return time.Now().Year() - birthDate.Year()
}
