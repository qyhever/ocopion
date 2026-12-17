package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ocopion/internal/config"
	"ocopion/internal/module/project"
	jwtpkg "ocopion/internal/pkg/jwt"
	"ocopion/internal/pkg/pagination"
	"ocopion/internal/pkg/response"

	"gorm.io/gorm"
)

type projectRepository struct {
	project.Repository
	calls int
	input project.ListRequest
}

type projectWriteRepository struct {
	project.Repository
	saved project.Project
}

func (r *projectWriteRepository) Create(_ context.Context, input *project.Project) error {
	input.ID = 10
	r.saved = *input
	return nil
}

func (r *projectWriteRepository) Update(_ context.Context, id int64, edit func(project.Project) (map[string]any, error)) (*project.Project, error) {
	if id != r.saved.ID {
		return nil, gorm.ErrRecordNotFound
	}
	fields, err := edit(r.saved)
	if err != nil {
		return nil, err
	}
	if name, ok := fields["name"].(string); ok {
		r.saved.Name = name
	}
	if description, ok := fields["description"].(string); ok {
		r.saved.Description = &description
	}
	if enabled, ok := fields["isEnabled"].(int8); ok {
		r.saved.IsEnabled = &enabled
	}
	updatedBy := fields["updatedBy"].(int64)
	r.saved.UpdatedBy = &updatedBy
	return &r.saved, nil
}

func (r *projectWriteRepository) Get(_ context.Context, id int64) (*project.Project, error) {
	if id != r.saved.ID || r.saved.DeletedAt.Valid {
		return nil, gorm.ErrRecordNotFound
	}
	return &r.saved, nil
}

func (r *projectWriteRepository) NameExists(_ context.Context, name string, excludeID *int64) (bool, error) {
	return r.saved.Name == name && (excludeID == nil || *excludeID != r.saved.ID), nil
}

func TestProjectCheckNameRoute(t *testing.T) {
	t.Setenv("OCOPION_ENV", "dev")
	previous := config.GlobalConfig
	t.Cleanup(func() { config.GlobalConfig = previous })
	config.GlobalConfig = &config.Config{JWT: config.JWTConfig{Secret: "project-test-secret"}}
	token, _, err := jwtpkg.GenToken(1)
	if err != nil {
		t.Fatal(err)
	}
	repo := &projectWriteRepository{saved: project.Project{ID: 10, Name: "Project"}}
	router := newRouter(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, project.NewController(project.NewService(repo)))
	for _, tc := range []struct {
		name, query   string
		status, code  int
		data, message string
	}{
		{"unauthenticated", "name=Project", http.StatusUnauthorized, response.CodeUnauthorized, "", ""},
		{"create with free name", "name=Other", http.StatusOK, response.CodeSuccess, `{"isRepeat":false}`, ""},
		{"create with occupied name", "name=%20Project%20", http.StatusOK, response.CodeSuccess, `{"isRepeat":true}`, ""},
		{"keep own name", "name=Project&id=10", http.StatusOK, response.CodeSuccess, `{"isRepeat":false}`, ""},
		{"rename to another project's name", "name=Project&id=11", http.StatusOK, response.CodeSuccess, `{"isRepeat":true}`, ""},
		{"missing name", "id=10", http.StatusOK, response.CodeFail, "", "name：不能为空"},
		{"blank name", "name=%20", http.StatusOK, response.CodeFail, "", "name：不能为空"},
		{"long name", "name=" + strings.Repeat("a", 101), http.StatusOK, response.CodeFail, "", "name：长度不能超过 100 个字符"},
		{"blank id", "name=Project&id=", http.StatusOK, response.CodeFail, "", "id：必须是正整数"},
		{"malformed id", "name=Project&id=no", http.StatusOK, response.CodeFail, "", "id：必须是正整数"},
		{"zero id", "name=Project&id=0", http.StatusOK, response.CodeFail, "", "id：必须是正整数"},
		{"negative id", "name=Project&id=-1", http.StatusOK, response.CodeFail, "", "id：必须是正整数"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/project/check-name?"+tc.query, nil)
			if tc.status != http.StatusUnauthorized {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			var result struct {
				Code    int
				Message string
				Data    json.RawMessage
			}
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || result.Code != tc.code ||
				tc.data != "" && string(result.Data) != tc.data ||
				tc.message != "" && result.Message != tc.message {
				t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
			}
		})
	}
}

func (r *projectWriteRepository) Delete(_ context.Context, ids []int64) error {
	for _, id := range ids {
		if id == r.saved.ID {
			r.saved.DeletedAt.Valid = true
		}
	}
	return nil
}

func TestProjectRecordRoutes(t *testing.T) {
	t.Setenv("OCOPION_ENV", "dev")
	previous := config.GlobalConfig
	t.Cleanup(func() { config.GlobalConfig = previous })
	config.GlobalConfig = &config.Config{JWT: config.JWTConfig{Secret: "project-test-secret"}}
	creator, _, err := jwtpkg.GenToken(1)
	if err != nil {
		t.Fatal(err)
	}
	editor, _, err := jwtpkg.GenToken(2147483648)
	if err != nil {
		t.Fatal(err)
	}
	repo := &projectWriteRepository{}
	router := newRouter(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, project.NewController(project.NewService(repo)))

	for _, tc := range []struct {
		label, method, path, token, body, message string
		check                                     func(*testing.T, project.ProjectResponse)
	}{
		{label: "unauthenticated create", method: http.MethodPost, path: "/api/project"},
		{label: "unauthenticated update", method: http.MethodPut, path: "/api/project/10"},
		{label: "unauthenticated get", method: http.MethodGet, path: "/api/project/10"},
		{label: "unauthenticated delete", method: http.MethodPost, path: "/api/project/delete", body: `{"ids":[10]}`},
		{label: "invalid type", method: http.MethodPost, path: "/api/project", token: creator, body: `{"name":"Project","type":"3","effectiveTimeStart":"2026-12-07T00:00:00Z","effectiveTimeEnd":"2026-12-08T00:00:00Z"}`, message: "type：只允许 1 或 2"},
		{label: "multiple invalid fields", method: http.MethodPost, path: "/api/project", token: creator, body: `{"isEnabled":2}`, message: "name：不能为空；type：不能为空；isEnabled：只允许 0 或 1；effectiveTimeStart：不能为空；effectiveTimeEnd：不能为空"},
		{label: "wrong JSON field type", method: http.MethodPost, path: "/api/project", token: creator, body: `{"name":"Project","type":1}`, message: "type：必须是字符串"},
		{label: "invalid JSON timestamp", method: http.MethodPost, path: "/api/project", token: creator, body: `{"name":"Project","type":"1","effectiveTimeEnd":"2026-12-08"}`, message: "effectiveTimeEnd：必须是 RFC3339 时间"},
		{label: "malformed JSON", method: http.MethodPost, path: "/api/project", token: creator, body: `{"name":}`, message: "请求体：JSON 格式不正确"},
		{label: "reversed create period", method: http.MethodPost, path: "/api/project", token: creator, body: `{"name":"Project","type":"1","effectiveTimeStart":"2026-12-09T00:00:00Z","effectiveTimeEnd":"2026-12-08T00:00:00Z"}`, message: "effectiveTimeStart：不能晚于 effectiveTimeEnd"},
		{label: "create", method: http.MethodPost, path: "/api/project", token: creator, body: `{"name":"  Project  ","type":"1","description":"detail","effectiveTimeStart":"2026-12-07T00:00:00Z","effectiveTimeEnd":"2026-12-08T00:00:00Z","createdBy":99,"isSystemDefault":1}`, check: func(t *testing.T, data project.ProjectResponse) {
			start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
			end := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
			if data.ID != 10 || data.Name != "Project" || data.Type != "1" || data.IsSystemDefault != 0 ||
				data.IsEnabled == nil || *data.IsEnabled != 1 || data.CreatedBy == nil || *data.CreatedBy != 1 ||
				data.UpdatedBy == nil || *data.UpdatedBy != 1 ||
				data.EffectiveTimeStart == nil || !data.EffectiveTimeStart.Equal(start) ||
				data.EffectiveTimeEnd == nil || !data.EffectiveTimeEnd.Equal(end) {
				t.Fatalf("unexpected create response: %+v", data)
			}
		}},
		{label: "invalid id", method: http.MethodPut, path: "/api/project/0", token: editor, body: `{"name":"Project"}`, message: "id：必须是正整数"},
		{label: "missing project", method: http.MethodPut, path: "/api/project/99", token: editor, body: `{"name":"Project"}`, message: "项目不存在"},
		{label: "empty update", method: http.MethodPut, path: "/api/project/10", token: editor, body: `{"name":null}`, message: "请求体：至少提供一个可更新字段"},
		{label: "reversed merged period", method: http.MethodPut, path: "/api/project/10", token: editor, body: `{"effectiveTimeStart":"2026-12-09T00:00:00Z"}`, message: "effectiveTimeStart：不能晚于 effectiveTimeEnd"},
		{label: "partial update", method: http.MethodPut, path: "/api/project/10", token: editor, body: `{"name":"Project","description":"","isEnabled":0,"type":null,"effectiveTimeEnd":null,"createdBy":99,"updatedBy":99}`, check: func(t *testing.T, data project.ProjectResponse) {
			end := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
			if data.Name != "Project" || data.Type != "1" || data.Description == nil || *data.Description != "" ||
				data.IsEnabled == nil || *data.IsEnabled != 0 || data.CreatedBy == nil || *data.CreatedBy != 1 ||
				data.UpdatedBy == nil || *data.UpdatedBy != 2147483648 || data.EffectiveTimeEnd == nil || !data.EffectiveTimeEnd.Equal(end) {
				t.Fatalf("unexpected update response: %+v", data)
			}
		}},
		{label: "invalid detail id", method: http.MethodGet, path: "/api/project/0", token: editor, message: "id：必须是正整数"},
		{label: "empty delete", method: http.MethodPost, path: "/api/project/delete", token: editor, body: `{"ids":[]}`, message: "ids：至少需要 1 项"},
		{label: "invalid batch", method: http.MethodPost, path: "/api/project/delete", token: editor, body: `{"ids":[10,0]}`, message: "ids[1]：必须是正整数"},
		{label: "detail", method: http.MethodGet, path: "/api/project/10", token: editor, check: func(t *testing.T, data project.ProjectResponse) {
			if data.ID != 10 || data.Name != "Project" || data.IsEnabled == nil || *data.IsEnabled != 0 {
				t.Fatalf("unexpected detail response: %+v", data)
			}
		}},
		{label: "batch delete", method: http.MethodPost, path: "/api/project/delete", token: editor, body: `{"ids":[10,99]}`},
		{label: "repeat delete", method: http.MethodPost, path: "/api/project/delete", token: editor, body: `{"ids":[10]}`},
		{label: "deleted detail", method: http.MethodGet, path: "/api/project/10", token: editor, message: "项目不存在"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			status, code := http.StatusOK, response.CodeSuccess
			if tc.token == "" {
				status, code = http.StatusUnauthorized, response.CodeUnauthorized
			} else {
				req.Header.Set("Authorization", "Bearer "+tc.token)
				if tc.message != "" {
					code = response.CodeFail
				}
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			var result struct {
				Code    int
				Message string
				Data    json.RawMessage
			}
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if w.Code != status || result.Code != code || tc.message != "" && result.Message != tc.message {
				t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
			}
			if tc.check != nil {
				var data project.ProjectResponse
				if err := json.Unmarshal(result.Data, &data); err != nil {
					t.Fatal(err)
				}
				tc.check(t, data)
			}
			if tc.path == "/api/project/delete" && code == response.CodeSuccess && string(result.Data) != "null" {
				t.Fatalf("expected null delete data: %s", w.Body.String())
			}
		})
	}
}

func (r *projectRepository) List(_ context.Context, _ pagination.Params, input project.ListRequest) ([]project.Project, int64, error) {
	r.calls++
	r.input = input
	return nil, 0, nil
}

func TestProjectListRoute(t *testing.T) {
	t.Setenv("OCOPION_ENV", "dev")
	previous := config.GlobalConfig
	t.Cleanup(func() { config.GlobalConfig = previous })
	config.GlobalConfig = &config.Config{JWT: config.JWTConfig{Secret: "project-test-secret"}}
	access, refresh, err := jwtpkg.GenToken(1)
	if err != nil {
		t.Fatal(err)
	}
	repo := &projectRepository{}
	router := newRouter(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, project.NewController(project.NewService(repo)))
	for _, tc := range []struct {
		name, query, token            string
		status, code, size            int
		sortField, sortValue, message string
	}{
		{name: "no token", status: http.StatusUnauthorized, code: response.CodeUnauthorized},
		{name: "refresh token", token: refresh, status: http.StatusUnauthorized, code: response.CodeUnauthorized},
		{"default pagination and sort", "", access, http.StatusOK, response.CodeSuccess, 10, "createTime", "desc", ""},
		{"invalid pagination fallback", "?pageNum=no&pageSize=0", access, http.StatusOK, response.CodeSuccess, 10, "createTime", "desc", ""},
		{"page cap and zero filters", "?pageNum=-1&pageSize=101&isEnabled=0&isSystemDefault=0&createTimeStart=&keyword=%20plan%20", access, http.StatusOK, response.CodeSuccess, 100, "createTime", "desc", ""},
		{"update time ascending", "?sortField=updateTime&sortValue=asc", access, http.StatusOK, response.CodeSuccess, 10, "updateTime", "asc", ""},
		{"sort field only", "?sortField=updateTime", access, http.StatusOK, response.CodeSuccess, 10, "updateTime", "desc", ""},
		{"sort direction only", "?sortValue=asc", access, http.StatusOK, response.CodeSuccess, 10, "createTime", "asc", ""},
		{"explicit descending", "?sortField=createTime&sortValue=desc", access, http.StatusOK, response.CodeSuccess, 10, "createTime", "desc", ""},
		{"empty sort parameters", "?sortField=&sortValue=", access, http.StatusOK, response.CodeSuccess, 10, "createTime", "desc", ""},
		{"unrecognized sort parameter", "?sortProp=updateTime", access, http.StatusOK, response.CodeSuccess, 10, "createTime", "desc", ""},
		{name: "invalid sort field", query: "?sortField=updatedAt", token: access, status: http.StatusOK, code: response.CodeFail, message: "sortField：只允许 createTime 或 updateTime"},
		{name: "invalid sort direction", query: "?sortValue=ASC", token: access, status: http.StatusOK, code: response.CodeFail, message: "sortValue：只允许 asc 或 desc"},
		{name: "invalid filter enum", query: "?type=3&isSystemDefault=2", token: access, status: http.StatusOK, code: response.CodeFail, message: "type：只允许 1 或 2；isSystemDefault：只允许 0 或 1"},
		{name: "invalid status", query: "?isEnabled=128", token: access, status: http.StatusOK, code: response.CodeFail, message: "isEnabled：必须是整数 0 或 1"},
		{name: "invalid time", query: "?updateTimeStart=2026-12-01", token: access, status: http.StatusOK, code: response.CodeFail, message: "updateTimeStart：必须是 RFC3339 时间"},
		{name: "reversed range", query: "?effectiveTimeStart=2026-12-02T00:00:00Z&effectiveTimeEnd=2026-12-01T00:00:00Z", token: access, status: http.StatusOK, code: response.CodeFail, message: "effectiveTimeStart：不能晚于 effectiveTimeEnd"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/project"+tc.query, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			before := repo.calls
			router.ServeHTTP(w, req)
			var result struct {
				Code    int                  `json:"code"`
				Message string               `json:"message"`
				Data    project.ListResponse `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || result.Code != tc.code {
				t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
			}
			if tc.code != response.CodeSuccess {
				if repo.calls != before || tc.message != "" && result.Message != tc.message {
					t.Fatalf("unexpected validation or authentication result: %s", w.Body.String())
				}
				return
			}
			if repo.calls != before+1 || result.Data.PageNum != 1 || result.Data.PageSize != tc.size || result.Data.Total != 0 || result.Data.List == nil || len(result.Data.List) != 0 {
				t.Fatalf("unexpected pagination: %s", w.Body.String())
			}
			if repo.input.SortField != tc.sortField || repo.input.SortValue != tc.sortValue {
				t.Fatalf("got sort field %q and direction %q, want %q and %q", repo.input.SortField, repo.input.SortValue, tc.sortField, tc.sortValue)
			}
			if tc.size == 100 {
				input := repo.input
				if input.IsEnabled == nil || *input.IsEnabled != 0 || input.IsSystemDefault == nil || *input.IsSystemDefault != 0 || input.CreateTimeStart != nil || input.Keyword != "plan" {
					t.Fatalf("unexpected filters: %+v", input)
				}
			} else if repo.input.IsEnabled != nil || repo.input.IsSystemDefault != nil {
				t.Fatalf("omitted filters were populated: %+v", repo.input)
			}
		})
	}
}
