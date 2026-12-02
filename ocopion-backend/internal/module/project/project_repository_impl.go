package project

import (
	"context"
	"errors"
	"time"

	"ocopion/internal/pkg/pagination"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormRepository struct{ db *gorm.DB }

func NewGormRepository(db *gorm.DB) *GormRepository { return &GormRepository{db: db} }

func (r *GormRepository) Create(ctx context.Context, project *Project) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(project).Error; err != nil {
			return translateWriteError(err)
		}
		return tx.First(project, project.ID).Error
	})
}

func (r *GormRepository) Update(ctx context.Context, id int64, edit func(Project) (map[string]any, error)) (*Project, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var project Project
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&project, id).Error; err != nil {
			return err
		}
		fields, err := edit(project)
		if err != nil {
			return err
		}
		if err := tx.Model(&Project{}).Where("id = ?", id).Updates(fields).Error; err != nil {
			return translateWriteError(err)
		}
		return tx.First(&project, id).Error
	})
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *GormRepository) Get(ctx context.Context, id int64) (*Project, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var project Project
	if err := r.db.WithContext(ctx).First(&project, id).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *GormRepository) NameExists(ctx context.Context, name string, excludeID *int64) (bool, error) {
	if r.db == nil {
		return false, gorm.ErrInvalidDB
	}
	query := r.db.WithContext(ctx).Model(&Project{}).Where("name = ?", name)
	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GormRepository) Delete(ctx context.Context, ids []int64) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.WithContext(ctx).Where("id IN ?", ids).Delete(&Project{}).Error
}

func translateWriteError(err error) error {
	var mysqlErr *mysql.MySQLError
	if errors.Is(err, gorm.ErrDuplicatedKey) || errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		// The auto-generated primary key is never supplied by these writes.
		return ErrNameExists
	}
	return err
}

func (r *GormRepository) List(ctx context.Context, page pagination.Params, input ListRequest) ([]Project, int64, error) {
	if r.db == nil {
		return nil, 0, gorm.ErrInvalidDB
	}
	query := r.db.WithContext(ctx).Model(&Project{})
	if input.Type != "" {
		query = query.Where("type = ?", input.Type)
	}
	if input.IsEnabled != nil {
		query = query.Where("isEnabled = ?", *input.IsEnabled)
	}
	if input.IsSystemDefault != nil {
		query = query.Where("isSystemDefault = ?", *input.IsSystemDefault)
	}
	if input.Keyword != "" {
		query = query.Where("(INSTR(name, ?) > 0 OR INSTR(CAST(id AS CHAR), ?) > 0)", input.Keyword, input.Keyword)
	}
	for _, bound := range []struct {
		condition string
		value     *time.Time
	}{
		{"createdAt >= ?", input.CreateTimeStart},
		{"createdAt <= ?", input.CreateTimeEnd},
		{"updatedAt >= ?", input.UpdateTimeStart},
		{"updatedAt <= ?", input.UpdateTimeEnd},
		{"(effectiveTimeEnd IS NULL OR effectiveTimeEnd >= ?)", input.EffectiveTimeStart},
		{"(effectiveTimeStart IS NULL OR effectiveTimeStart <= ?)", input.EffectiveTimeEnd},
	} {
		if bound.value != nil {
			query = query.Where(bound.condition, *bound.value)
		}
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	projects := make([]Project, 0)
	// Check before multiplying so a large page number cannot wrap the offset.
	if total == 0 || int64(page.PageNum-1) > (total-1)/int64(page.PageSize) {
		return projects, total, nil
	}
	sortColumn := "createdAt"
	if input.SortField == "updateTime" {
		sortColumn = "updatedAt"
	}
	query = query.Order(clause.OrderByColumn{
		Column: clause.Column{Name: sortColumn},
		Desc:   input.SortValue != "asc",
	}).Order(clause.OrderByColumn{
		Column: clause.Column{Name: "id"},
		Desc:   true,
	})
	if err := query.Limit(page.PageSize).Offset(page.Offset()).Find(&projects).Error; err != nil {
		return nil, 0, err
	}
	return projects, total, nil
}

var _ Repository = (*GormRepository)(nil)
