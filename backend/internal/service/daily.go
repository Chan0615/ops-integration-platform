package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
)

// DailyService 日报条目业务逻辑。
type DailyService struct {
	repo  *repository.DailyRepo
	users *repository.SysRepo
}

func NewDailyService(repo *repository.DailyRepo, users *repository.SysRepo) *DailyService {
	return &DailyService{repo: repo, users: users}
}

// validDate 校验 YYYY-MM-DD。
func validDate(s string) bool {
	_, err := time.ParseInLocation("2006-01-02", s, time.Local)
	return err == nil
}

// normalize 补齐默认字段并过滤空条目。
func (s *DailyService) normalize(ctx context.Context, userID int64, fallbackDate string, source string, entries []model.DailyEntry) ([]model.DailyEntry, error) {
	if fallbackDate == "" {
		fallbackDate = time.Now().Format("2006-01-02")
	}
	assignee := ""
	if userID > 0 {
		if u, err := s.users.GetUser(ctx, userID); err == nil {
			if u.RealName != "" {
				assignee = u.RealName
			} else {
				assignee = u.Username
			}
		}
	}

	clean := make([]model.DailyEntry, 0, len(entries))
	for _, e := range entries {
		e.Text = strings.TrimSpace(e.Text)
		if e.Text == "" {
			continue
		}
		if e.EntryDate == "" || !validDate(e.EntryDate) {
			e.EntryDate = fallbackDate
		}
		if e.Status == "" {
			e.Status = "完成"
		}
		if e.Type == "" {
			e.Type = "其他"
		}
		if e.Assignee == "" {
			e.Assignee = assignee
		}
		if source != "" {
			e.Source = source
		}
		if e.Source == "" {
			e.Source = "manual"
		}
		clean = append(clean, e)
	}
	if len(clean) == 0 {
		return nil, httpx.ErrBadRequest("没有可保存的日报条目")
	}
	return clean, nil
}

// List 查询某用户某时间范围的日报条目。
func (s *DailyService) List(ctx context.Context, userID int64, from, to string) ([]model.DailyEntry, error) {
	if userID <= 0 {
		return nil, httpx.ErrBadRequest("无法识别当前用户")
	}
	return s.repo.List(ctx, userID, from, to)
}

// ReplaceWeek 用给定条目覆盖某用户 [from, to] 范围内的日报。
func (s *DailyService) ReplaceWeek(ctx context.Context, userID int64, from, to string, entries []model.DailyEntry) ([]model.DailyEntry, error) {
	if userID <= 0 {
		return nil, httpx.ErrBadRequest("无法识别当前用户")
	}
	if from == "" || to == "" || !validDate(from) || !validDate(to) {
		return nil, httpx.ErrBadRequest("日期范围无效")
	}
	if from > to {
		return nil, httpx.ErrBadRequest("起始日期不能晚于结束日期")
	}
	clean, err := s.normalize(ctx, userID, from, "manual", entries)
	if err != nil {
		return nil, err
	}
	if err := s.repo.ReplaceRange(ctx, userID, from, to, clean); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, userID, from, to)
}

// Append 追加日报条目（供 MCP 使用）。
func (s *DailyService) Append(ctx context.Context, userID int64, defaultDate, source string, entries []model.DailyEntry) ([]model.DailyEntry, error) {
	if userID <= 0 {
		return nil, httpx.ErrBadRequest("无法识别用户")
	}
	clean, err := s.normalize(ctx, userID, defaultDate, source, entries)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Append(ctx, userID, clean); err != nil {
		return nil, err
	}
	return clean, nil
}

// Delete 删除某条日报。
func (s *DailyService) Delete(ctx context.Context, id, userID int64) error {
	if userID <= 0 {
		return httpx.ErrBadRequest("无法识别当前用户")
	}
	if err := s.repo.Delete(ctx, id, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return httpx.ErrNotFound("日报条目不存在")
		}
		return err
	}
	return nil
}