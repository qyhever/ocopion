package project

import (
	"errors"
	"strconv"

	"ocopion/internal/middleware"
	"ocopion/internal/pkg/apperr"
	"ocopion/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

type Controller struct{ service *Service }

func NewController(service *Service) *Controller { return &Controller{service: service} }

func (ctl *Controller) Create(c *gin.Context) {
	var input CreateRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		respondError(c, apperr.ErrInvalidInput)
		return
	}
	userID := int64(c.GetUint64(middleware.ContextUserIDKey))
	project, err := ctl.service.Create(c.Request.Context(), input, userID)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, newProjectResponse(*project))
}

func (ctl *Controller) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		respondError(c, apperr.ErrInvalidInput)
		return
	}
	input := UpdateRequest{ID: id}
	if err := c.ShouldBindJSON(&input); err != nil {
		respondError(c, apperr.ErrInvalidInput)
		return
	}
	userID := int64(c.GetUint64(middleware.ContextUserIDKey))
	project, err := ctl.service.Update(c.Request.Context(), input, userID)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, newProjectResponse(*project))
}

func (ctl *Controller) CheckName(c *gin.Context) {
	var input CheckNameRequest
	if err := c.ShouldBindQuery(&input); err != nil {
		respondError(c, apperr.ErrInvalidInput)
		return
	}
	isRepeat, err := ctl.service.CheckName(c.Request.Context(), input)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, CheckNameResponse{IsRepeat: isRepeat})
}

func (ctl *Controller) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, apperr.ErrInvalidInput)
		return
	}
	input := GetRequest{ID: id}
	project, err := ctl.service.Get(c.Request.Context(), input.ID)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, newProjectResponse(*project))
}

func (ctl *Controller) Delete(c *gin.Context) {
	var input DeleteRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		respondError(c, apperr.ErrInvalidInput)
		return
	}
	if err := ctl.service.Delete(c.Request.Context(), input.IDs); err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, (*DeleteResponse)(nil))
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperr.ErrInvalidInput):
		response.Fail(c, apperr.ErrInvalidInput.Error())
	case errors.Is(err, ErrNameExists):
		response.Fail(c, ErrNameExists.Error())
	case errors.Is(err, gorm.ErrRecordNotFound):
		response.Fail(c, "项目不存在")
	default:
		response.Fail(c, "操作失败")
	}
}

func (ctl *Controller) List(c *gin.Context) {
	values := c.Request.URL.Query()
	for key := range values {
		if values.Get(key) == "" {
			values.Del(key)
		}
	}
	for _, key := range []string{"pageNum", "pageSize"} {
		// Match the existing list endpoints' fallback for malformed pagination.
		if _, err := strconv.Atoi(values.Get(key)); err != nil {
			values.Del(key)
		}
	}
	var input ListRequest
	if err := binding.MapFormWithTag(&input, values, "form"); err != nil {
		response.Fail(c, apperr.ErrInvalidInput.Error())
		return
	}
	result, err := ctl.service.List(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, apperr.ErrInvalidInput) {
			response.Fail(c, apperr.ErrInvalidInput.Error())
			return
		}
		response.Fail(c, "操作失败")
		return
	}
	response.Success(c, newListResponse(result))
}
