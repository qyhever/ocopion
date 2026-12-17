package project

import (
	"time"

	"gorm.io/gorm"
)

// Project maps to the existing projects table.
type Project struct {
	ID                 int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	Name               string         `json:"name"`
	Description        *string        `json:"description"`
	Type               string         `json:"type"`
	IsEnabled          *int8          `json:"isEnabled" gorm:"column:isEnabled;not null;default:1"`
	IsSystemDefault    int8           `json:"isSystemDefault" gorm:"column:isSystemDefault;not null;default:0"`
	EffectiveTimeStart *time.Time     `json:"effectiveTimeStart" gorm:"column:effectiveTimeStart"`
	EffectiveTimeEnd   *time.Time     `json:"effectiveTimeEnd" gorm:"column:effectiveTimeEnd"`
	CreatedAt          time.Time      `json:"createdAt" gorm:"column:createdAt"`
	CreatedBy          *int64         `json:"createdBy" gorm:"column:createdBy"`
	UpdatedAt          time.Time      `json:"updatedAt" gorm:"column:updatedAt"`
	UpdatedBy          *int64         `json:"updatedBy" gorm:"column:updatedBy"`
	DeletedAt          gorm.DeletedAt `json:"-" gorm:"column:deletedAt;index:idx_project_deleted_at"`
}

func (Project) TableName() string { return "projects" }

type CreateRequest struct {
	Name               string    `json:"name" binding:"required"`
	Description        *string   `json:"description" binding:"omitempty,max=500"`
	Type               string    `json:"type" binding:"required,oneof=1 2"`
	IsEnabled          *int8     `json:"isEnabled" binding:"omitempty,oneof=0 1"`
	EffectiveTimeStart time.Time `json:"effectiveTimeStart" binding:"required"`
	EffectiveTimeEnd   time.Time `json:"effectiveTimeEnd" binding:"required"`
}

type UpdateRequest struct {
	ID                 int64      `json:"-"`
	Name               *string    `json:"name" binding:"omitempty,required"`
	Description        *string    `json:"description" binding:"omitempty,max=500"`
	Type               *string    `json:"type" binding:"omitempty,oneof=1 2"`
	IsEnabled          *int8      `json:"isEnabled" binding:"omitempty,oneof=0 1"`
	EffectiveTimeStart *time.Time `json:"effectiveTimeStart"`
	EffectiveTimeEnd   *time.Time `json:"effectiveTimeEnd"`
}

type GetRequest struct {
	ID int64 `json:"-" uri:"id" binding:"gt=0"`
}

type CheckNameRequest struct {
	Name string `form:"name" binding:"required"`
	ID   *int64 `form:"id" binding:"omitempty,gt=0"`
}

type CheckNameResponse struct {
	IsRepeat bool `json:"isRepeat"`
}

type DeleteRequest struct {
	IDs []int64 `json:"ids" binding:"min=1,dive,gt=0"`
}

// DeleteResponse is returned as a nil pointer so the response includes null data.
type DeleteResponse struct{}

type ListRequest struct {
	PageNum            int        `form:"pageNum"`
	PageSize           int        `form:"pageSize"`
	SortField          string     `form:"sortField" binding:"omitempty,oneof=createTime updateTime"`
	SortValue          string     `form:"sortValue" binding:"omitempty,oneof=asc desc"`
	Type               string     `form:"type" binding:"omitempty,oneof=1 2"`
	IsEnabled          *int8      `form:"isEnabled" binding:"omitempty,oneof=0 1"`
	IsSystemDefault    *int8      `form:"isSystemDefault" binding:"omitempty,oneof=0 1"`
	Keyword            string     `form:"keyword"` // Matches a substring of the name or ID.
	CreateTimeStart    *time.Time `form:"createTimeStart"`
	CreateTimeEnd      *time.Time `form:"createTimeEnd"`
	UpdateTimeStart    *time.Time `form:"updateTimeStart"`
	UpdateTimeEnd      *time.Time `form:"updateTimeEnd"`
	EffectiveTimeStart *time.Time `form:"effectiveTimeStart"`
	EffectiveTimeEnd   *time.Time `form:"effectiveTimeEnd"`
}

// ProjectResponse is the data returned by create, update, and get and used for list items.
type ProjectResponse struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	Description        *string    `json:"description"`
	Type               string     `json:"type"`
	IsEnabled          *int8      `json:"isEnabled"`
	IsSystemDefault    int8       `json:"isSystemDefault"`
	EffectiveTimeStart *time.Time `json:"effectiveTimeStart"`
	EffectiveTimeEnd   *time.Time `json:"effectiveTimeEnd"`
	CreatedAt          time.Time  `json:"createdAt"`
	CreatedBy          *int64     `json:"createdBy"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	UpdatedBy          *int64     `json:"updatedBy"`
}

func newProjectResponse(project Project) ProjectResponse {
	return ProjectResponse{
		ID:                 project.ID,
		Name:               project.Name,
		Description:        project.Description,
		Type:               project.Type,
		IsEnabled:          project.IsEnabled,
		IsSystemDefault:    project.IsSystemDefault,
		EffectiveTimeStart: project.EffectiveTimeStart,
		EffectiveTimeEnd:   project.EffectiveTimeEnd,
		CreatedAt:          project.CreatedAt,
		CreatedBy:          project.CreatedBy,
		UpdatedAt:          project.UpdatedAt,
		UpdatedBy:          project.UpdatedBy,
	}
}

type ListResult struct {
	List     []Project `json:"list"`
	PageNum  int       `json:"pageNum"`
	PageSize int       `json:"pageSize"`
	Total    int64     `json:"total"`
}

type ListResponse struct {
	List     []ProjectResponse `json:"list"`
	PageNum  int               `json:"pageNum"`
	PageSize int               `json:"pageSize"`
	Total    int64             `json:"total"`
}

func newListResponse(result ListResult) ListResponse {
	list := make([]ProjectResponse, 0, len(result.List))
	for _, project := range result.List {
		list = append(list, newProjectResponse(project))
	}
	return ListResponse{List: list, PageNum: result.PageNum, PageSize: result.PageSize, Total: result.Total}
}
