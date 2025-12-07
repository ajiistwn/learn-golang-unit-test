package service

import (
	"learn-golang-unit-test/entity"
	"learn-golang-unit-test/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var categoryRepositoryMock = &repository.CategoryRepositoryMock{Mock: mock.Mock{}}
var categoryService = CategoryService{Repository: categoryRepositoryMock} 

func TestCategoryService_Get(t *testing.T) {
	categoryRepositoryMock.Mock.On("FindById", "1").Return(nil)
	category, err := categoryService.Get("1")
	assert.Nil(t, category)
	assert.NotNil(t, err)
	assert.Equal(t, "category not found", err.Error())
}

func TestCategoryService_GetSuccess(t *testing.T) {
	categoryData := entity.Category{
		ID:   2,
		Name: "Gadget",
	}
	categoryRepositoryMock.Mock.On("FindById", "2").Return(categoryData)
	result, err := categoryService.Get("2")
	assert.NotNil(t, result)
	assert.Nil(t, err)
	assert.Equal(t, categoryData.ID, result.ID)
	assert.Equal(t, categoryData.Name, result.Name)
}