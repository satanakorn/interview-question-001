package models

import "time"

type Person struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	FirstName string    `json:"firstName" gorm:"size:100;not null"`
	LastName  string    `json:"lastName" gorm:"size:100;not null"`
	BirthDate time.Time `json:"birthDate" gorm:"type:date;not null"`
	Address   string    `json:"address" gorm:"type:text"`
	Age       int       `json:"age" gorm:"-"`
}

type CreatePersonInput struct {
	FirstName string `json:"firstName" binding:"required"`
	LastName  string `json:"lastName" binding:"required"`
	BirthDate string `json:"birthDate" binding:"required"`
	Address   string `json:"address"`
}

type PersonListResponse struct {
	Items    []Person `json:"items"`
	Total    int64    `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
}
