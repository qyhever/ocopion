package project

import (
	"context"

	"ocopion/internal/pkg/pagination"
)

type Repository interface {
	Create(context.Context, *Project) error
	Update(context.Context, int64, func(Project) (map[string]any, error)) (*Project, error)
	Get(context.Context, int64) (*Project, error)
	NameExists(ctx context.Context, name string, excludeID *int64) (bool, error)
	Delete(context.Context, []int64) error
	List(context.Context, pagination.Params, ListRequest) ([]Project, int64, error)
}
