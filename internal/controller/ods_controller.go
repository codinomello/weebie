package controller

import (
	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/service"
)

var ErrODSNotFound = service.ErrODSNotFound

type ODSController struct {
	service *service.ODSService
}

func NewODSController() *ODSController {
	return &ODSController{service: service.NewODSService()}
}

func (c *ODSController) GetAllODS() []domain.ODS {
	return c.service.GetAllODS()
}

func (c *ODSController) GetODSByNumber(number int) (*domain.ODS, error) {
	return c.service.GetODSByNumber(number)
}
