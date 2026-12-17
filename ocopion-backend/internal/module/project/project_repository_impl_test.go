package project

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// OCOPION_PROJECT_TEST_DSN points to a MySQL test database initialized with sql/init.sql.
func TestProjectWriteMySQL(t *testing.T) {
	dsn := os.Getenv("OCOPION_PROJECT_TEST_DSN")
	if dsn == "" {
		t.Skip("OCOPION_PROJECT_TEST_DSN is not set")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	prefix := fmt.Sprintf("project-test-%d-", time.Now().UnixNano())
	t.Cleanup(func() {
		if err := db.Unscoped().Where("name LIKE ?", prefix+"%").Delete(&Project{}).Error; err != nil {
			t.Error(err)
		}
	})

	service := NewService(NewGormRepository(db))
	ctx := t.Context()
	const userID = 2147483648
	create := func(name, projectType string, enabled *int8) (*Project, error) {
		start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
		return service.Create(ctx, CreateRequest{
			Name: name, Type: projectType, IsEnabled: enabled,
			EffectiveTimeStart: start, EffectiveTimeEnd: start.Add(time.Hour),
		}, userID)
	}
	disabled := int8(0)
	name := prefix + "A"
	first, err := create(name, "1", &disabled)
	if err != nil {
		t.Fatal(err)
	}
	if first.IsEnabled == nil || *first.IsEnabled != 0 || first.CreatedBy == nil || *first.CreatedBy != userID {
		t.Fatalf("unexpected stored project: %+v", first)
	}
	isRepeat, err := service.CheckName(ctx, CheckNameRequest{Name: name})
	if err != nil || !isRepeat {
		t.Fatalf("checking disabled project's name: isRepeat=%v, err=%v", isRepeat, err)
	}
	isRepeat, err = service.CheckName(ctx, CheckNameRequest{Name: name, ID: &first.ID})
	if err != nil || isRepeat {
		t.Fatalf("checking the project's own name: isRepeat=%v, err=%v", isRepeat, err)
	}
	_, err = create(" "+name+" ", "2", nil)
	if !errors.Is(err, ErrNameExists) {
		t.Fatalf("creating with disabled project's name: %v", err)
	}
	second, err := create(prefix+"B", "2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if second.IsEnabled == nil || *second.IsEnabled != 1 {
		t.Fatalf("unexpected default enabled value: %v", second.IsEnabled)
	}
	_, err = service.Update(ctx, UpdateRequest{ID: second.ID, Name: &name}, userID)
	if !errors.Is(err, ErrNameExists) {
		t.Fatalf("renaming to an occupied name: %v", err)
	}
	startTime := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	endTime := startTime.Add(time.Hour)
	description := ""
	updated, err := service.Update(ctx, UpdateRequest{
		ID: second.ID, Description: &description, IsEnabled: &disabled,
		EffectiveTimeStart: &startTime, EffectiveTimeEnd: &endTime,
	}, userID+1)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != second.Name || updated.CreatedBy == nil || *updated.CreatedBy != userID ||
		updated.UpdatedBy == nil || *updated.UpdatedBy != userID+1 || updated.IsEnabled == nil ||
		*updated.IsEnabled != 0 || updated.Description == nil || *updated.Description != "" ||
		updated.EffectiveTimeStart == nil || !updated.EffectiveTimeStart.Equal(startTime) ||
		updated.EffectiveTimeEnd == nil || !updated.EffectiveTimeEnd.Equal(endTime) {
		t.Fatalf("unexpected stored update: %+v", updated)
	}
	if _, err := service.Update(ctx, UpdateRequest{ID: first.ID, Name: &name}, userID); err != nil {
		t.Fatalf("keeping current name: %v", err)
	}
	if detail, err := service.Get(ctx, first.ID); err != nil || detail.Name != name {
		t.Fatalf("getting stored project: %+v, %v", detail, err)
	}
	if err := service.Delete(ctx, []int64{first.ID}); err != nil {
		t.Fatal(err)
	}
	isRepeat, err = service.CheckName(ctx, CheckNameRequest{Name: name})
	if err != nil || isRepeat {
		t.Fatalf("checking soft-deleted project's name: isRepeat=%v, err=%v", isRepeat, err)
	}
	if _, err := service.Get(ctx, first.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("getting a soft-deleted project: %v", err)
	}
	_, err = service.Update(ctx, UpdateRequest{ID: first.ID, Name: &name}, userID)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("editing a soft-deleted project: %v", err)
	}
	if _, err := service.Update(ctx, UpdateRequest{ID: second.ID, Name: &name}, userID); err != nil {
		t.Fatalf("reusing soft-deleted name: %v", err)
	}
	if err := service.Delete(ctx, []int64{first.ID, second.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := create(name, "1", nil); err != nil {
		t.Fatalf("creating with name used by two soft-deleted projects: %v", err)
	}

	start := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			_, err := create(prefix+"concurrent", "1", nil)
			results <- err
		}()
	}
	close(start)
	err1, err2 := <-results, <-results
	if !(err1 == nil && errors.Is(err2, ErrNameExists) || err2 == nil && errors.Is(err1, ErrNameExists)) {
		t.Fatalf("concurrent creates returned %v and %v", err1, err2)
	}
}

func TestProjectListOrder(t *testing.T) {
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "project@tcp(127.0.0.1:3306)/project",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	var countSQL, listSQL string
	err = db.Callback().Query().After("gorm:query").Register("test:capture_query", func(tx *gorm.DB) {
		if count, ok := tx.Statement.Dest.(*int64); ok {
			// Simulate a nonempty result so List runs its paginated query.
			*count = 3
			tx.RowsAffected = 1
			countSQL = tx.Statement.SQL.String()
			// Mirror the statement cleanup that GORM skips in DryRun mode.
			tx.Statement.SQL.Reset()
			tx.Statement.Vars = nil
			return
		}
		listSQL = tx.Dialector.Explain(tx.Statement.SQL.String(), tx.Statement.Vars...)
	})
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(NewGormRepository(db))
	for _, tc := range []struct {
		name, field, direction, order string
	}{
		{"default", "", "", "`createdAt` DESC,`id` DESC"},
		{"update time ascending", "updateTime", "asc", "`updatedAt`,`id` DESC"},
		{"update time descending", "updateTime", "desc", "`updatedAt` DESC,`id` DESC"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			countSQL, listSQL = "", ""
			result, err := service.List(t.Context(), ListRequest{
				PageNum: 2, PageSize: 2, SortField: tc.field, SortValue: tc.direction,
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.Total != 3 || !strings.HasPrefix(countSQL, "SELECT count(*)") || strings.Contains(countSQL, "ORDER BY") {
				t.Fatalf("unexpected count result %d from %s", result.Total, countSQL)
			}
			// GORM emits ascending order by leaving the direction implicit.
			wantSuffix := " ORDER BY " + tc.order + " LIMIT 2 OFFSET 2"
			if !strings.HasSuffix(listSQL, wantSuffix) {
				t.Fatalf("list SQL = %q, want suffix %q", listSQL, wantSuffix)
			}
		})
	}
}
