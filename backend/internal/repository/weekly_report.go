package repository

import (
	"context"
	"database/sql"
	"strings"

	"chanops/internal/model"
)

// WeeklyReportRepo 周报数据访问。
type WeeklyReportRepo struct {
	db *sql.DB
}

func NewWeeklyReportRepo(db *sql.DB) *WeeklyReportRepo {
	return &WeeklyReportRepo{db: db}
}

// ListFilter 周报列表过滤条件。
type ListFilter struct {
	Page          int
	PageSize      int
	Author        string
	Status        string
	Keyword       string
	WeekStart     string // 已归一化到周一（2006-01-02）
	WeekStartFrom string // 起止过滤，归一化到周一
	WeekStartTo   string
}

const weeklyReportColumns = `id, author, week_start, week_end, title, status, COALESCE(summary, ''), content, COALESCE(submitted_at, ''), created_at, updated_at`

func scanReport(row interface{ Scan(dest ...any) error }) (*model.WeeklyReport, error) {
	r := &model.WeeklyReport{}
	if err := row.Scan(
		&r.ID, &r.Author, &r.WeekStart, &r.WeekEnd, &r.Title, &r.Status,
		&r.Summary, &r.Content, &r.SubmittedAt, &r.CreatedAt, &r.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if r.Content == nil {
		r.Content = model.Sections{}
	}
	return r, nil
}

func buildWhere(f ListFilter) (string, []any) {
	clauses := []string{"1=1"}
	args := []any{}
	if f.Author != "" {
		clauses = append(clauses, "author = ?")
		args = append(args, f.Author)
	}
	if f.Status != "" {
		clauses = append(clauses, "status = ?")
		args = append(args, f.Status)
	}
	if f.WeekStart != "" {
		clauses = append(clauses, "week_start = ?")
		args = append(args, f.WeekStart)
	}
	if f.WeekStartFrom != "" {
		clauses = append(clauses, "week_start >= ?")
		args = append(args, f.WeekStartFrom)
	}
	if f.WeekStartTo != "" {
		clauses = append(clauses, "week_start <= ?")
		args = append(args, f.WeekStartTo)
	}
	if f.Keyword != "" {
		clauses = append(clauses, "(title LIKE ? OR summary LIKE ? OR author LIKE ?)")
		kw := "%" + f.Keyword + "%"
		args = append(args, kw, kw, kw)
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// List 分页查询周报。
func (r *WeeklyReportRepo) List(ctx context.Context, f ListFilter) ([]model.WeeklyReport, int64, error) {
	where, args := buildWhere(f)

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM weekly_reports"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page := f.Page
	if page < 1 {
		page = 1
	}
	size := f.PageSize
	if size < 1 {
		size = 20
	}

	query := "SELECT " + weeklyReportColumns + " FROM weekly_reports" + where +
		" ORDER BY week_start DESC, updated_at DESC LIMIT ? OFFSET ?"
	args = append(args, size, (page-1)*size)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]model.WeeklyReport, 0, size)
	for rows.Next() {
		item, err := scanReport(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *item)
	}
	return list, total, rows.Err()
}

// GetByID 按主键查询。
func (r *WeeklyReportRepo) GetByID(ctx context.Context, id int64) (*model.WeeklyReport, error) {
	row := r.db.QueryRowContext(ctx,
		"SELECT "+weeklyReportColumns+" FROM weekly_reports WHERE id = ?", id)
	return scanReport(row)
}

// GetByAuthorWeek 按作者 + 周一日期查询。
func (r *WeeklyReportRepo) GetByAuthorWeek(ctx context.Context, author, weekStart string) (*model.WeeklyReport, error) {
	row := r.db.QueryRowContext(ctx,
		"SELECT "+weeklyReportColumns+" FROM weekly_reports WHERE author = ? AND week_start = ?", author, weekStart)
	return scanReport(row)
}

// CountByAuthorWeek 统计同一作者同一周（排除指定 id）的记录数，用于唯一性校验。
func (r *WeeklyReportRepo) CountByAuthorWeek(ctx context.Context, author, weekStart string, excludeID int64) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM weekly_reports WHERE author = ? AND week_start = ? AND id <> ?",
		author, weekStart, excludeID,
	).Scan(&n)
	return n, err
}

// DistinctAuthors 已有作者列表（供筛选下拉）。
func (r *WeeklyReportRepo) DistinctAuthors(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT DISTINCT author FROM weekly_reports WHERE author <> '' ORDER BY author")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	authors := []string{}
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			return nil, err
		}
		authors = append(authors, a)
	}
	return authors, rows.Err()
}

// SummaryStats 统计总数 / 草稿 / 已提交 / 作者数。
func (r *WeeklyReportRepo) SummaryStats(ctx context.Context) (total, draft, submitted, authors int64, err error) {
	err = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(SUM(status = 'draft'), 0), COALESCE(SUM(status = 'submitted'), 0), COUNT(DISTINCT author)
		 FROM weekly_reports`,
	).Scan(&total, &draft, &submitted, &authors)
	return
}

// DailyReportCounts 近 N 天每日周报数量（按创建日期）。
func (r *WeeklyReportRepo) DailyReportCounts(ctx context.Context, days int) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT DATE_FORMAT(created_at, '%Y-%m-%d') AS d, COUNT(*) AS c
		 FROM weekly_reports
		 WHERE created_at >= DATE_SUB(CURDATE(), INTERVAL ? DAY)
		 GROUP BY d`, days-1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int64{}
	for rows.Next() {
		var d string
		var c int64
		if err := rows.Scan(&d, &c); err != nil {
			return nil, err
		}
		m[d] = c
	}
	return m, rows.Err()
}

// WeeklyReportCounts 近 N 周每周周报数量（按周起始）。
func (r *WeeklyReportRepo) WeeklyReportCounts(ctx context.Context, sinceMonday string) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT week_start, COUNT(*) AS c FROM weekly_reports WHERE week_start >= ? GROUP BY week_start`, sinceMonday)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int64{}
	for rows.Next() {
		var d string
		var c int64
		if err := rows.Scan(&d, &c); err != nil {
			return nil, err
		}
		m[d] = c
	}
	return m, rows.Err()
}

// RecentReports 最近更新的 N 条周报。
func (r *WeeklyReportRepo) RecentReports(ctx context.Context, limit int) ([]model.WeeklyReport, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT "+weeklyReportColumns+" FROM weekly_reports ORDER BY updated_at DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []model.WeeklyReport{}
	for rows.Next() {
		item, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *item)
	}
	return list, rows.Err()
}

// Create 插入周报并回填 ID。
func (r *WeeklyReportRepo) Create(ctx context.Context, rp *model.WeeklyReport) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO weekly_reports (author, week_start, week_end, title, status, summary, content)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		rp.Author, rp.WeekStart, rp.WeekEnd, rp.Title, rp.Status, rp.Summary, rp.Content,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	rp.ID = id
	return nil
}

// Update 更新草稿周报（status 保持草稿）。
func (r *WeeklyReportRepo) Update(ctx context.Context, rp *model.WeeklyReport) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE weekly_reports
		 SET author = ?, week_start = ?, week_end = ?, title = ?, summary = ?, content = ?
		 WHERE id = ? AND status = ?`,
		rp.Author, rp.WeekStart, rp.WeekEnd, rp.Title, rp.Summary, rp.Content,
		rp.ID, model.StatusDraft,
	)
	return err
}

// Submit 提交周报。
func (r *WeeklyReportRepo) Submit(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE weekly_reports SET status = ?, submitted_at = NOW() WHERE id = ? AND status = ?",
		model.StatusSubmitted, id, model.StatusDraft,
	)
	return err
}

// Withdraw 撤回周报：submitted → draft，清空 submitted_at。
func (r *WeeklyReportRepo) Withdraw(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE weekly_reports SET status = ?, submitted_at = NULL WHERE id = ? AND status = ?",
		model.StatusDraft, id, model.StatusSubmitted,
	)
	return err
}

// Delete 删除周报。
func (r *WeeklyReportRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM weekly_reports WHERE id = ?", id)
	return err
}
