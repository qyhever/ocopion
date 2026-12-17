package project

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"ocopion/internal/pkg/apperr"
	"ocopion/internal/pkg/pagination"
)

var ErrNameExists = errors.New("项目名称已存在")

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func validateName(name string) error {
	if name == "" {
		return &apperr.FieldError{Field: "name", Reason: "不能为空"}
	}
	if utf8.RuneCountInString(name) > 100 {
		return &apperr.FieldError{Field: "name", Reason: "长度不能超过 100 个字符"}
	}
	return nil
}

func validType(projectType string) bool {
	return projectType == "1" || projectType == "2"
}

func validEnabled(enabled *int8) bool {
	return enabled == nil || *enabled == 0 || *enabled == 1
}

func validDescription(description *string) bool {
	return description == nil || utf8.RuneCountInString(*description) <= 500
}

func validPeriod(start, end *time.Time) bool {
	return start == nil || end == nil || !start.After(*end)
}

func (s *Service) Create(ctx context.Context, input CreateRequest, userID int64) (*Project, error) {
	name := strings.TrimSpace(input.Name)
	if err := validateName(name); err != nil {
		return nil, err
	}
	if userID <= 0 || !validType(input.Type) || !validDescription(input.Description) || !validEnabled(input.IsEnabled) {
		return nil, apperr.ErrInvalidInput
	}
	if input.EffectiveTimeStart.IsZero() {
		return nil, &apperr.FieldError{Field: "effectiveTimeStart", Reason: "不能为空"}
	}
	if input.EffectiveTimeEnd.IsZero() {
		return nil, &apperr.FieldError{Field: "effectiveTimeEnd", Reason: "不能为空"}
	}
	if input.EffectiveTimeStart.After(input.EffectiveTimeEnd) {
		return nil, &apperr.FieldError{Field: "effectiveTimeStart", Reason: "不能晚于 effectiveTimeEnd"}
	}
	enabled := int8(1)
	if input.IsEnabled != nil {
		enabled = *input.IsEnabled
	}
	project := &Project{
		Name: name, Description: input.Description, Type: input.Type, IsEnabled: &enabled,
		EffectiveTimeStart: &input.EffectiveTimeStart, EffectiveTimeEnd: &input.EffectiveTimeEnd,
		CreatedBy: &userID, UpdatedBy: &userID,
	}
	if err := s.repo.Create(ctx, project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *Service) Update(ctx context.Context, input UpdateRequest, userID int64) (*Project, error) {
	if input.ID <= 0 || userID <= 0 || !validDescription(input.Description) || !validEnabled(input.IsEnabled) {
		return nil, apperr.ErrInvalidInput
	}
	fields := make(map[string]any)
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if err := validateName(name); err != nil {
			return nil, err
		}
		fields["name"] = name
	}
	if input.Type != nil {
		if !validType(*input.Type) {
			return nil, apperr.ErrInvalidInput
		}
		fields["type"] = *input.Type
	}
	if input.Description != nil {
		fields["description"] = *input.Description
	}
	if input.IsEnabled != nil {
		fields["isEnabled"] = *input.IsEnabled
	}
	if input.EffectiveTimeStart != nil {
		fields["effectiveTimeStart"] = *input.EffectiveTimeStart
	}
	if input.EffectiveTimeEnd != nil {
		fields["effectiveTimeEnd"] = *input.EffectiveTimeEnd
	}
	if len(fields) == 0 {
		return nil, &apperr.FieldError{Field: "请求体", Reason: "至少提供一个可更新字段"}
	}
	fields["updatedBy"] = userID

	return s.repo.Update(ctx, input.ID, func(current Project) (map[string]any, error) {
		start, end := current.EffectiveTimeStart, current.EffectiveTimeEnd
		if input.EffectiveTimeStart != nil {
			start = input.EffectiveTimeStart
		}
		if input.EffectiveTimeEnd != nil {
			end = input.EffectiveTimeEnd
		}
		if !validPeriod(start, end) {
			if input.EffectiveTimeStart == nil && input.EffectiveTimeEnd != nil {
				return nil, &apperr.FieldError{Field: "effectiveTimeEnd", Reason: "不能早于 effectiveTimeStart"}
			}
			return nil, &apperr.FieldError{Field: "effectiveTimeStart", Reason: "不能晚于 effectiveTimeEnd"}
		}
		return fields, nil
	})
}

func (s *Service) CheckName(ctx context.Context, input CheckNameRequest) (bool, error) {
	name := strings.TrimSpace(input.Name)
	if err := validateName(name); err != nil {
		return false, err
	}
	if input.ID != nil && *input.ID <= 0 {
		return false, apperr.ErrInvalidInput
	}
	return s.repo.NameExists(ctx, name, input.ID)
}

func (s *Service) Get(ctx context.Context, id int64) (*Project, error) {
	if id <= 0 {
		return nil, apperr.ErrInvalidInput
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return apperr.ErrInvalidInput
	}
	for _, id := range ids {
		if id <= 0 {
			return apperr.ErrInvalidInput
		}
	}
	return s.repo.Delete(ctx, ids)
}

func (s *Service) List(ctx context.Context, input ListRequest) (ListResult, error) {
	switch input.SortField {
	case "":
		input.SortField = "createTime"
	case "createTime", "updateTime":
	default:
		return ListResult{}, apperr.ErrInvalidInput
	}
	switch input.SortValue {
	case "":
		input.SortValue = "desc"
	case "asc", "desc":
	default:
		return ListResult{}, apperr.ErrInvalidInput
	}

	for _, bounds := range []struct {
		field      string
		start, end *time.Time
	}{
		{"createTime", input.CreateTimeStart, input.CreateTimeEnd},
		{"updateTime", input.UpdateTimeStart, input.UpdateTimeEnd},
		{"effectiveTime", input.EffectiveTimeStart, input.EffectiveTimeEnd},
	} {
		if !validPeriod(bounds.start, bounds.end) {
			return ListResult{}, &apperr.FieldError{Field: bounds.field + "Start", Reason: "不能晚于 " + bounds.field + "End"}
		}
	}
	page := pagination.Normalize(input.PageNum, input.PageSize)
	input.Keyword = strings.TrimSpace(input.Keyword)
	projects, total, err := s.repo.List(ctx, page, input)
	return ListResult{List: projects, PageNum: page.PageNum, PageSize: page.PageSize, Total: total}, err
}
