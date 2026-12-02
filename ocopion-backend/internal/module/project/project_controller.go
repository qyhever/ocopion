package project

import (
	"errors"
	"net/url"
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
	if message := bindJSON(c, &input); message != "" {
		response.Fail(c, message)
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
	var path GetRequest
	if err := c.ShouldBindUri(&path); err != nil {
		response.Fail(c, "id：必须是正整数")
		return
	}
	input := UpdateRequest{ID: path.ID}
	if message := bindJSON(c, &input); message != "" {
		response.Fail(c, message)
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
	values, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		response.Fail(c, "查询参数：格式不正确")
		return
	}
	if err := binding.MapFormWithTag(&input, values, "form"); err != nil {
		response.Fail(c, "id：必须是正整数")
		return
	}
	if err := binding.Validator.ValidateStruct(&input); err != nil {
		response.Fail(c, validationMessage(err, &input, "form"))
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
	var input GetRequest
	if err := c.ShouldBindUri(&input); err != nil {
		response.Fail(c, "id：必须是正整数")
		return
	}
	project, err := ctl.service.Get(c.Request.Context(), input.ID)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, newProjectResponse(*project))
}

func (ctl *Controller) Delete(c *gin.Context) {
	var input DeleteRequest
	if message := bindJSON(c, &input); message != "" {
		response.Fail(c, message)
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
		respondInvalidInput(c, err)
	case errors.Is(err, ErrNameExists):
		response.Fail(c, ErrNameExists.Error())
	case errors.Is(err, gorm.ErrRecordNotFound):
		response.Fail(c, "项目不存在")
	default:
		response.Fail(c, "操作失败")
	}
}

func respondInvalidInput(c *gin.Context, err error) {
	var fieldErr *apperr.FieldError
	if errors.As(err, &fieldErr) {
		response.Fail(c, fieldErr.Error())
		return
	}
	response.Fail(c, apperr.ErrInvalidInput.Error())
}

func (ctl *Controller) List(c *gin.Context) {
	values, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		response.Fail(c, "查询参数：格式不正确")
		return
	}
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
		response.Fail(c, listQueryFormatMessage(values))
		return
	}
	if err := binding.Validator.ValidateStruct(&input); err != nil {
		response.Fail(c, validationMessage(err, &input, "form"))
		return
	}
	result, err := ctl.service.List(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, apperr.ErrInvalidInput) {
			respondInvalidInput(c, err)
			return
		}
		response.Fail(c, "操作失败")
		return
	}
	response.Success(c, newListResponse(result))
}
