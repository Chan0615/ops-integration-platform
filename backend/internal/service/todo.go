package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
)

type TodoService struct {
	Repo  *repository.TodoRepo
	users *repository.SysRepo
}

func NewTodoService(repo *repository.TodoRepo, users *repository.SysRepo) *TodoService {
	return &TodoService{Repo: repo, users: users}
}

func ValidTodoDate(date string) bool {
	parsed, err := time.Parse(time.DateOnly, date)
	return err == nil && parsed.Year() >= 1000
}

func (s *TodoService) Save(ctx context.Context, item *model.TodoItem) (*model.TodoItem, error) {
	item.Title = strings.TrimSpace(item.Title)
	if item.Title == "" || utf8.RuneCountInString(item.Title) > 200 {
		return nil, httpx.ErrBadRequest("待办事项须为 1 至 200 字")
	}
	if len(item.Content) > 65535 {
		return nil, httpx.ErrBadRequest("工作内容过长")
	}
	if item.Priority < 0 || item.Priority > 3 {
		return nil, httpx.ErrBadRequest("优先级须为 P0 至 P3")
	}
	if item.DueDate != "" && !ValidTodoDate(item.DueDate) {
		return nil, httpx.ErrBadRequest("截止日期须为有效的 YYYY-MM-DD 日期")
	}
	if item.UserID != nil {
		if _, err := s.users.GetUser(ctx, *item.UserID); errors.Is(err, sql.ErrNoRows) {
			return nil, httpx.ErrBadRequest("执行人不存在")
		} else if err != nil {
			return nil, err
		}
	}
	if item.ID == 0 {
		id, err := s.Repo.Create(ctx, item)
		if err != nil {
			return nil, err
		}
		item.ID = id
	} else if err := s.Repo.Update(ctx, item); err != nil {
		return nil, err
	}
	return s.Repo.Get(ctx, item.ID)
}

// ---------- 自定义字段 ----------

func validFieldType(t string) bool {
	switch t {
	case model.FieldText, model.FieldURL, model.FieldImage, model.FieldSelect:
		return true
	}
	return false
}

// SaveField 新增 / 修改自定义字段。
func (s *TodoService) SaveField(ctx context.Context, f *model.TodoField) (*model.TodoField, error) {
	f.Name = strings.TrimSpace(f.Name)
	f.Type = strings.TrimSpace(f.Type)
	if f.Type == "" {
		f.Type = model.FieldText
	}
	if f.Name == "" || utf8.RuneCountInString(f.Name) > 32 {
		return nil, httpx.ErrBadRequest("字段名称须为 1 至 32 字")
	}
	if !validFieldType(f.Type) {
		return nil, httpx.ErrBadRequest("字段类型无效（支持 text / url / image / select）")
	}
	if f.Type == model.FieldSelect && strings.TrimSpace(f.Options) == "" {
		return nil, httpx.ErrBadRequest("select 类型需要填写选项（逗号分隔）")
	}
	if f.ID == 0 {
		id, err := s.Repo.CreateField(ctx, f)
		if err != nil {
			return nil, err
		}
		f.ID = id
	} else if err := s.Repo.UpdateField(ctx, f); err != nil {
		return nil, err
	}
	return s.Repo.GetField(ctx, f.ID)
}

// DeleteField 删除自定义字段。
func (s *TodoService) DeleteField(ctx context.Context, id int64) error {
	if err := s.Repo.DeleteField(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return httpx.ErrNotFound("自定义字段不存在")
		}
		return err
	}
	return nil
}
