package mail

import (
	"errors"

	"ocopion/internal/pkg/apperr"
	"ocopion/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

type Controller struct{ service *Service }

func NewController(service *Service) *Controller { return &Controller{service: service} }

func (ctl *Controller) Send(c *gin.Context) {
	var input SendRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, apperr.ErrInvalidInput.Error())
		return
	}
	if err := ctl.service.Send(input); err != nil {
		if errors.Is(err, apperr.ErrInvalidInput) {
			response.Fail(c, apperr.ErrInvalidInput.Error())
			return
		}
		response.Fail(c, err.Error())
		return
	}
	response.Success(c, nil)
}
