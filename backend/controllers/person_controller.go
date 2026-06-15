package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"person-management.com/person-management/models"
	"person-management.com/person-management/services"
	"github.com/gin-gonic/gin"
)

type PersonController struct {
	personService *services.PersonService
}

func NewPersonController(personService *services.PersonService) *PersonController {
	return &PersonController{personService: personService}
}


func (controller *PersonController) GetAll(context *gin.Context) {
	page, err := strconv.Atoi(context.DefaultQuery("page", "1"))
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "page ไม่ถูกต้อง"})
		return
	}

	pageSize, err := strconv.Atoi(context.DefaultQuery("pageSize", "10"))
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "pageSize ไม่ถูกต้อง"})
		return
	}

	result, err := controller.personService.GetAll(page, pageSize)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, result)
}


func (controller *PersonController) GetByID(context *gin.Context) {
	id, err := strconv.ParseUint(context.Param("id"), 10, 32)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "id ไม่ถูกต้อง"})
		return
	}

	person, err := controller.personService.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, services.ErrPersonNotFound) {
			context.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, person)
}


func (controller *PersonController) Create(context *gin.Context) {
	var input models.CreatePersonInput
	if err := context.ShouldBindJSON(&input); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	person, err := controller.personService.Create(input)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusCreated, person)
}
