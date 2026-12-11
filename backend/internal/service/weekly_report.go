package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
)

// WeeklyReportService 周报业务逻辑。
type WeeklyReportService struct {
	repo  *repository.WeeklyReportRepo
	daily *repository.DailyRepo
}

func NewWeeklyReportService(repo *repository.WeeklyReportRepo, daily *repository.DailyRepo) *WeeklyReportService {
	return &WeeklyReportService{repo: repo, daily: daily}
}

// Input 创建 / 修改周报的入参。
type Input struct {
	Author    string         `json:"author"`
	WeekStart string         `json:"week_start"`
	Title     string         `json:"title"`
	Summary   string         `json:"summary"`
	Content   model.Sections `json:"content"`
}

// parseDate 兼容多种日期格式。
func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "2006-01-02 15:04:05", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析日期 %q", s)
}

// MondayOf 返回日期所在周的周一（2006-01-02）。
func MondayOf(s string) (string, error) {
	t, err := parseDate(s)
	if err != nil {
		return "", httpx.ErrBadRequest("week_start 日期格式不正确，应为 YYYY-MM-DD")
	}
	offset := (int(t.Weekday()) + 6) % 7 // 周一=0
	monday := t.AddDate(0, 0, -offset)
	return monday.Format("2006-01-02"), nil
}

// sundayOf 返回某个周一的周日。
func sundayOf(monday string) (string, error) {
	t, err := time.ParseInLocation("2006-01-02", monday, time.Local)
	if err != nil {
		return "", err
	}
	return t.AddDate(0, 0, 6).Format("2006-01-02"), nil
}

// defaultTitle 生成“2026年 第50周 工作周报”。
func defaultTitle(monday string) string {
	t, _ := time.ParseInLocation("2006-01-02", monday, time.Local)
	year, week := t.ISOWeek()
	return fmt.Sprintf("%d 年第 %d 周工作周报", year, week)
}

// normalizeContent 保证四个固定板块齐全，过滤空条目。
func normalizeContent(content model.Sections) model.Sections {
	merged := model.DefaultSections()
	if content == nil {
		return merged
	}
	byKey := make(map[string][]model.WorkItem, len(content))
	for _, sec := range content {
		items := make([]model.WorkItem, 0, len(sec.Items))
		for _, it := range sec.Items {
			if text := strings.TrimSpace(it.Text); text != "" {
				if it.Date == "" {
					it.Date = time.Now().Format("2006-01-02")
				}
				items = append(items, model.WorkItem{Date: it.Date, Project: it.Project, Type: it.Type, Text: text, Assignee: it.Assignee, Status: it.Status})
			}
		}
		if len(items) > 0 || sec.Key != "" {
			byKey[sec.Key] = items
		}
	}
	for i := range merged {
		if items, ok := byKey[merged[i].Key]; ok {
			merged[i].Items = items
		} else {
			merged[i].Items = []model.WorkItem{}
		}
	}
	return merged
}

func validateInput(in Input) (string, string, error) {
	author := strings.TrimSpace(in.Author)
	if author == "" {
		return "", "", httpx.ErrBadRequest("作者不能为空")
	}
	if len(author) > 64 {
		return "", "", httpx.ErrBadRequest("作者长度不能超过 64 个字符")
	}
	monday, err := MondayOf(in.WeekStart)
	if err != nil {
		return "", "", err
	}
	return author, monday, nil
}

func (s *WeeklyReportService) build(in Input, author, monday string, status string) (*model.WeeklyReport, error) {
	end, err := sundayOf(monday)
	if err != nil {
		return nil, httpx.ErrBadRequest("日期计算失败")
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = defaultTitle(monday)
	}
	return &model.WeeklyReport{
		Author:    author,
		WeekStart: monday,
		WeekEnd:   end,
		Title:     title,
		Status:    status,
		Summary:   strings.TrimSpace(in.Summary),
		Content:   normalizeContent(in.Content),
	}, nil
}

// List 分页查询，自动把周过滤条件归一化到周一。
func (s *WeeklyReportService) List(ctx context.Context, f repository.ListFilter) ([]model.WeeklyReport, int64, error) {
	if f.WeekStart != "" {
		monday, err := MondayOf(f.WeekStart)
		if err != nil {
			return nil, 0, err
		}
		f.WeekStart = monday
	}
	if f.WeekStartFrom != "" {
		monday, err := MondayOf(f.WeekStartFrom)
		if err != nil {
			return nil, 0, err
		}
		f.WeekStartFrom = monday
	}
	if f.WeekStartTo != "" {
		monday, err := MondayOf(f.WeekStartTo)
		if err != nil {
			return nil, 0, err
		}
		f.WeekStartTo = monday
	}
	return s.repo.List(ctx, f)
}

// Get 查询详情。
func (s *WeeklyReportService) Get(ctx context.Context, id int64) (*model.WeeklyReport, error) {
	rp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, httpx.ErrNotFound("周报不存在")
		}
		return nil, err
	}
	return rp, nil
}

// Create 新建草稿周报。
func (s *WeeklyReportService) Create(ctx context.Context, in Input) (*model.WeeklyReport, error) {
	author, monday, err := validateInput(in)
	if err != nil {
		return nil, err
	}
	if n, err := s.repo.CountByAuthorWeek(ctx, author, monday, 0); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, httpx.ErrConflict(fmt.Sprintf("%s 在 %s 这一周的周报已存在", author, monday))
	}
	rp, err := s.build(in, author, monday, model.StatusDraft)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, rp); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, rp.ID)
}

// Update 更新草稿周报。
func (s *WeeklyReportService) Update(ctx context.Context, id int64, in Input) (*model.WeeklyReport, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.Status != model.StatusDraft {
		return nil, httpx.ErrConflict("已提交的周报不能编辑")
	}
	author, monday, err := validateInput(in)
	if err != nil {
		return nil, err
	}
	if n, err := s.repo.CountByAuthorWeek(ctx, author, monday, id); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, httpx.ErrConflict(fmt.Sprintf("%s 在 %s 这一周的周报已存在", author, monday))
	}
	rp, err := s.build(in, author, monday, model.StatusDraft)
	if err != nil {
		return nil, err
	}
	rp.ID = id
	if err := s.repo.Update(ctx, rp); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

// Submit 提交周报（幂等：已提交直接返回，不报错）。
func (s *WeeklyReportService) Submit(ctx context.Context, id int64) (*model.WeeklyReport, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.Status != model.StatusDraft {
		return existing, nil
	}
	if err := s.repo.Submit(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

// Withdraw 撤回周报：submitted → draft，清空 submitted_at。
func (s *WeeklyReportService) Withdraw(ctx context.Context, id int64) (*model.WeeklyReport, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.Status != model.StatusSubmitted {
		return existing, nil
	}
	if err := s.repo.Withdraw(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

// Generate 把某用户 [monday, sunday] 的日报汇总进周报草稿的“本周工作”板块。
// 已提交的周报需 force=true 才会撤回后覆盖（前端做二次确认）。
func (s *WeeklyReportService) Generate(ctx context.Context, userID int64, author, weekStart string, force bool) (*model.WeeklyReport, error) {
	author = strings.TrimSpace(author)
	if author == "" {
		return nil, httpx.ErrBadRequest("作者不能为空")
	}
	monday, err := MondayOf(weekStart)
	if err != nil {
		return nil, err
	}
	sunday, err := sundayOf(monday)
	if err != nil {
		return nil, httpx.ErrBadRequest("日期计算失败")
	}
	if userID <= 0 {
		return nil, httpx.ErrBadRequest("无法识别当前用户")
	}

	entries, err := s.daily.List(ctx, userID, monday, sunday)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, httpx.ErrConflict("本周（" + monday + " ~ " + sunday + "）还没有日报条目，请先在「今日」写一点内容")
	}

	items := buildWorkItems(entries)

	existing, err := s.repo.GetByAuthorWeek(ctx, author, monday)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	if existing == nil {
		content := model.DefaultSections()
		content[0].Items = items
		rp := &model.WeeklyReport{
			Author:    author,
			WeekStart: monday,
			WeekEnd:   sunday,
			Title:     defaultTitle(monday),
			Status:    model.StatusDraft,
			Summary:   "",
			Content:   content,
		}
		if err := s.repo.Create(ctx, rp); err != nil {
			return nil, err
		}
		return s.repo.GetByID(ctx, rp.ID)
	}

	// 已提交：没有 force 时提示先撤回；有 force 时先撤回再覆盖。
	if existing.Status == model.StatusSubmitted {
		if !force {
			return nil, httpx.ErrConflict("本周周报已提交，需要二次确认才能用最新日报覆盖")
		}
		if err := s.repo.Withdraw(ctx, existing.ID); err != nil {
			return nil, err
		}
		existing.Status = model.StatusDraft
		existing.SubmittedAt = ""
	}

	content := normalizeContent(existing.Content)
	if idx := sectionIndex(content, "done"); idx >= 0 {
		content[idx].Items = items
	}
	existing.Content = content
	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, existing.ID)
}

// buildWorkItems 把日报条目转换为周报条目。
func buildWorkItems(entries []model.DailyEntry) []model.WorkItem {
	items := make([]model.WorkItem, 0, len(entries))
	for _, e := range entries {
		items = append(items, model.WorkItem{
			Date: e.EntryDate, Project: e.Project, Type: e.Type,
			Text: e.Text, Assignee: e.Assignee, Status: e.Status,
		})
	}
	return items
}

// Delete 删除草稿周报。
func (s *WeeklyReportService) Delete(ctx context.Context, id int64) error {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if existing.Status != model.StatusDraft {
		return httpx.ErrConflict("已提交的周报不能删除")
	}
	return s.repo.Delete(ctx, id)
}

// Authors 返回已有作者列表。
func (s *WeeklyReportService) Authors(ctx context.Context) ([]string, error) {
	return s.repo.DistinctAuthors(ctx)
}

// ---------- 统计 ----------

type DayCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type WeekCount struct {
	WeekStart string `json:"week_start"`
	WeekEnd   string `json:"week_end"`
	Count     int64  `json:"count"`
}

type StatsResult struct {
	Total     int64                `json:"total"`
	Draft     int64                `json:"draft"`
	Submitted int64                `json:"submitted"`
	Authors   int64                `json:"authors"`
	Daily     []DayCount           `json:"daily"`
	Weekly    []WeekCount          `json:"weekly"`
	Recent    []model.WeeklyReport `json:"recent"`
}

// Stats 周报统计（近 7 天每日 + 近 8 周每周 + 汇总 + 最近更新）。
func (s *WeeklyReportService) Stats(ctx context.Context) (*StatsResult, error) {
	total, draft, submitted, authors, err := s.repo.SummaryStats(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	offset := (int(today.Weekday()) + 6) % 7
	thisMonday := today.AddDate(0, 0, -offset)

	dailyMap, err := s.repo.DailyReportCounts(ctx, 7)
	if err != nil {
		return nil, err
	}
	daily := make([]DayCount, 0, 7)
	for i := 6; i >= 0; i-- {
		d := today.AddDate(0, 0, -i).Format("2006-01-02")
		daily = append(daily, DayCount{Date: d, Count: dailyMap[d]})
	}

	sinceMonday := thisMonday.AddDate(0, 0, -7*7)
	weeklyMap, err := s.repo.WeeklyReportCounts(ctx, sinceMonday.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	weekly := make([]WeekCount, 0, 8)
	for i := 7; i >= 0; i-- {
		m := thisMonday.AddDate(0, 0, -7*i)
		weekly = append(weekly, WeekCount{
			WeekStart: m.Format("2006-01-02"),
			WeekEnd:   m.AddDate(0, 0, 6).Format("2006-01-02"),
			Count:     weeklyMap[m.Format("2006-01-02")],
		})
	}

	recent, err := s.repo.RecentReports(ctx, 5)
	if err != nil {
		return nil, err
	}

	return &StatsResult{
		Total:     total,
		Draft:     draft,
		Submitted: submitted,
		Authors:   authors,
		Daily:     daily,
		Weekly:    weekly,
		Recent:    recent,
	}, nil
}

func sectionIndex(content model.Sections, key string) int {
	for i, sec := range content {
		if sec.Key == key {
			return i
		}
	}
	return -1
}
