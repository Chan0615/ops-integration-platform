package repository

import (
	"context"
	"database/sql"

	"chanops/internal/model"
)

// DailyRepo 日报条目数据访问。
type DailyRepo struct {
	db *sql.DB
}

func NewDailyRepo(db *sql.DB) *DailyRepo { return &DailyRepo{db: db} }

const dailyColumns = `id, user_id, DATE_FORMAT(entry_date, '%Y-%m-%d'), project, type, text, COALESCE(assignee, ''), status, source, created_at, updated_at`

func scanDaily(row interface{ Scan(dest ...any) error }) (*model.DailyEntry, error) {
	e := &model.DailyEntry{}
	if err := row.Scan(&e.ID, &e.UserID, &e.EntryDate, &e.Project, &e.Type, &e.Text, &e.Assignee, &e.Status, &e.Source, &e.CreatedAt, &e.UpdatedAt); err != nil {
		return nil, err
	}
	return e, nil
}

// List 某用户某时间范围的日报条目。
func (r *DailyRepo) List(ctx context.Context, userID int64, from, to string) ([]model.DailyEntry, error) {
	query := "SELECT " + dailyColumns + " FROM daily_entries WHERE user_id = ? AND deleted_at IS NULL"
	args := []any{userID}
	if from != "" {
		query += " AND entry_date >= ?"
		args = append(args, from)
	}
	if to != "" {
		query += " AND entry_date <= ?"
		args = append(args, to)
	}
	query += " ORDER BY entry_date ASC, id ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []model.DailyEntry{}
	for rows.Next() {
		e, err := scanDaily(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *e)
	}
	return list, rows.Err()
}

// ReplaceRange 覆盖某用户在 [from, to] 日期范围内的全部日报条目。
func (r *DailyRepo) ReplaceRange(ctx context.Context, userID int64, from, to string, entries []model.DailyEntry) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	args := []any{userID}
	where := "user_id = ? AND deleted_at IS NULL"
	if from != "" {
		where += " AND entry_date >= ?"
		args = append(args, from)
	}
	if to != "" {
		where += " AND entry_date <= ?"
		args = append(args, to)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE daily_entries SET deleted_at = NOW() WHERE "+where, args...); err != nil {
		return err
	}
	for _, e := range entries {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO daily_entries (user_id, entry_date, project, type, text, assignee, status, source) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			userID, e.EntryDate, e.Project, e.Type, e.Text, e.Assignee, e.Status, e.Source); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Append 追加日报条目（每条条目自身带日期）。
func (r *DailyRepo) Append(ctx context.Context, userID int64, entries []model.DailyEntry) error {
	for _, e := range entries {
		if _, err := r.db.ExecContext(ctx,
			"INSERT INTO daily_entries (user_id, entry_date, project, type, text, assignee, status, source) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			userID, e.EntryDate, e.Project, e.Type, e.Text, e.Assignee, e.Status, e.Source); err != nil {
			return err
		}
	}
	return nil
}

// Delete 软删除某条日报。
func (r *DailyRepo) Delete(ctx context.Context, id, userID int64) error {
	res, err := r.db.ExecContext(ctx, "UPDATE daily_entries SET deleted_at = NOW() WHERE id = ? AND user_id = ? AND deleted_at IS NULL", id, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}