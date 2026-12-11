package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"chanops/internal/model"
)

// TodoRepo 待办跟进数据访问，只负责 SQL。
type TodoRepo struct {
	db *sql.DB
}

func NewTodoRepo(db *sql.DB) *TodoRepo { return &TodoRepo{db: db} }

const todoSource = ` FROM (SELECT t.*, COALESCE(u.username, '') AS assignee,
 COALESCE(NULLIF(u.real_name, ''), u.username, '') AS assignee_name
 FROM todo_items t LEFT JOIN sys_users u ON u.id = t.user_id) AS todos`

const todoColumns = `id, title, COALESCE(content, ''), assignee, user_id, assignee_name, priority,
 COALESCE(DATE_FORMAT(due_date, '%Y-%m-%d'), ''), is_done, COALESCE(DATE_FORMAT(completed_at, '%Y-%m-%d %H:%i:%s'), ''),
 CASE WHEN is_done = 1 THEN 'done' WHEN due_date IS NOT NULL AND due_date < CURDATE() THEN 'overdue' ELSE 'pending' END,
 GREATEST(DATEDIFF(CURDATE(), due_date), 0),
 COALESCE(extra_json, '{}'),
 created_at, updated_at`

func scanTodo(row interface{ Scan(dest ...any) error }) (*model.TodoItem, error) {
	item := &model.TodoItem{}
	var isDone int
	var overdue sql.NullInt64
	var extraRaw string
	if err := row.Scan(&item.ID, &item.Title, &item.Content, &item.Assignee, &item.UserID, &item.AssigneeName, &item.Priority,
		&item.DueDate, &isDone, &item.CompletedAt, &item.Status, &overdue, &extraRaw,
		&item.CreatedAt, &item.UpdatedAt); err != nil {
		return nil, err
	}
	item.IsDone = isDone != 0
	if overdue.Valid {
		item.OverdueDays = &overdue.Int64
	}
	item.Extra = map[string]string{}
	if extraRaw != "" {
		_ = json.Unmarshal([]byte(extraRaw), &item.Extra)
	}
	if item.Extra == nil {
		item.Extra = map[string]string{}
	}
	return item, nil
}

func marshalExtra(extra map[string]string) (any, error) {
	if len(extra) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(extra)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

type TodoFilter struct {
	Status   string
	Assignee string
	Priority string
	DueFrom  string
	DueTo    string
	Keyword  string
	GroupBy  string
	Sort     string
	Page     int
	PageSize int
}

func todoWhere(f TodoFilter) (string, []any) {
	clauses := []string{"deleted_at IS NULL"}
	args := []any{}
	switch f.Status {
	case "done":
		clauses = append(clauses, "is_done = 1")
	case "overdue":
		clauses = append(clauses, "is_done = 0 AND due_date IS NOT NULL AND due_date < CURDATE()")
	case "pending":
		clauses = append(clauses, "is_done = 0 AND (due_date IS NULL OR due_date >= CURDATE())")
	}
	if f.Assignee != "" {
		clauses = append(clauses, "assignee = ?")
		args = append(args, f.Assignee)
	}
	if f.Priority != "" {
		clauses = append(clauses, "priority = ?")
		args = append(args, f.Priority)
	}
	if f.DueFrom != "" {
		clauses = append(clauses, "due_date >= ?")
		args = append(args, f.DueFrom)
	}
	if f.DueTo != "" {
		clauses = append(clauses, "due_date <= ?")
		args = append(args, f.DueTo)
	}
	if f.Keyword != "" {
		clauses = append(clauses, "(title LIKE ? OR content LIKE ? OR assignee LIKE ?)")
		kw := "%" + f.Keyword + "%"
		args = append(args, kw, kw, kw)
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func todoOrder(f TodoFilter) string {
	group := ""
	switch f.GroupBy {
	case "status":
		group = "CASE WHEN is_done = 1 THEN 2 WHEN due_date IS NOT NULL AND due_date < CURDATE() THEN 0 ELSE 1 END, "
	case "assignee":
		group = "assignee, "
	case "priority":
		group = "priority, "
	}
	switch f.Sort {
	case "created_at":
		return " ORDER BY " + group + "created_at DESC, id DESC"
	case "priority":
		return " ORDER BY " + group + "priority ASC, due_date IS NULL ASC, due_date ASC, id DESC"
	default:
		return " ORDER BY " + group + "is_done ASC, due_date IS NULL ASC, due_date ASC, created_at DESC, id DESC"
	}
}

func (r *TodoRepo) List(ctx context.Context, f TodoFilter) ([]model.TodoItem, int64, []TodoAssigneeCount, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, 0, nil, err
	}
	defer tx.Rollback()
	where, args := todoWhere(f)
	var total int64
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*)"+todoSource+where, args...).Scan(&total); err != nil {
		return nil, 0, nil, err
	}
	var groups []TodoAssigneeCount
	if f.GroupBy != "" {
		groups, err = todoGroupCounts(ctx, tx, f)
		if err != nil {
			return nil, 0, nil, err
		}
	}
	query := "SELECT " + todoColumns + todoSource + where + todoOrder(f) + " LIMIT ? OFFSET ?"
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, nil, err
	}
	defer rows.Close()
	items := make([]model.TodoItem, 0, f.PageSize)
	for rows.Next() {
		item, err := scanTodo(rows)
		if err != nil {
			return nil, 0, nil, err
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, nil, err
	}
	return items, total, groups, tx.Commit()
}

func (r *TodoRepo) Get(ctx context.Context, id int64) (*model.TodoItem, error) {
	return scanTodo(r.db.QueryRowContext(ctx, "SELECT "+todoColumns+todoSource+" WHERE id = ? AND deleted_at IS NULL", id))
}

func (r *TodoRepo) Create(ctx context.Context, item *model.TodoItem) (int64, error) {
	var due any
	if item.DueDate != "" {
		due = item.DueDate
	}
	extra, err := marshalExtra(item.Extra)
	if err != nil {
		return 0, err
	}
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO todo_items (title, content, user_id, priority, due_date, extra_json) VALUES (?, ?, ?, ?, ?, ?)",
		item.Title, item.Content, item.UserID, item.Priority, due, extra)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *TodoRepo) Update(ctx context.Context, item *model.TodoItem) error {
	var due any
	if item.DueDate != "" {
		due = item.DueDate
	}
	extra, err := marshalExtra(item.Extra)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		"UPDATE todo_items SET title = ?, content = ?, user_id = ?, priority = ?, due_date = ?, extra_json = ? WHERE id = ? AND deleted_at IS NULL",
		item.Title, item.Content, item.UserID, item.Priority, due, extra, item.ID)
	return err
}

func (r *TodoRepo) SetDone(ctx context.Context, id int64, done bool) error {
	if done {
		_, err := r.db.ExecContext(ctx, "UPDATE todo_items SET is_done = 1, completed_at = COALESCE(completed_at, NOW()) WHERE id = ? AND deleted_at IS NULL", id)
		return err
	}
	_, err := r.db.ExecContext(ctx, "UPDATE todo_items SET is_done = 0, completed_at = NULL WHERE id = ? AND deleted_at IS NULL", id)
	return err
}

func (r *TodoRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "UPDATE todo_items SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

type TodoAssigneeCount struct {
	Assignee string `json:"assignee"`
	Count    int64  `json:"count"`
}

func (r *TodoRepo) Stats(ctx context.Context) (total, pending, done, overdue int64, byAssignee []TodoAssigneeCount, err error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*),
		COALESCE(SUM(is_done = 0 AND (due_date IS NULL OR due_date >= CURDATE())), 0),
		COALESCE(SUM(is_done = 1), 0),
		COALESCE(SUM(is_done = 0 AND due_date IS NOT NULL AND due_date < CURDATE()), 0)
		FROM todo_items WHERE deleted_at IS NULL`).Scan(&total, &pending, &done, &overdue)
	if err != nil {
		return
	}
	byAssignee, err = todoGroupCounts(ctx, tx, TodoFilter{GroupBy: "assignee"})
	if err == nil {
		err = tx.Commit()
	}
	return
}

func todoGroupCounts(ctx context.Context, tx *sql.Tx, filter TodoFilter) ([]TodoAssigneeCount, error) {
	column := "assignee"
	switch filter.GroupBy {
	case "priority":
		column = "CAST(priority AS CHAR)"
	case "status":
		column = "CASE WHEN is_done = 1 THEN 'done' WHEN due_date < CURDATE() THEN 'overdue' ELSE 'pending' END"
	}
	where, args := todoWhere(filter)
	rows, err := tx.QueryContext(ctx, "SELECT "+column+" AS group_key, COUNT(*)"+todoSource+where+" GROUP BY group_key ORDER BY COUNT(*) DESC, group_key", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := []TodoAssigneeCount{}
	for rows.Next() {
		var item TodoAssigneeCount
		if err := rows.Scan(&item.Assignee, &item.Count); err != nil {
			return nil, err
		}
		counts = append(counts, item)
	}
	return counts, rows.Err()
}

func TodoPriorityValid(priority int) bool { return priority >= 0 && priority <= 3 }

func TodoStatusValid(status string) bool {
	return status == "" || status == "pending" || status == "done" || status == "overdue"
}

func TodoSortValid(sort string) bool {
	return sort == "" || sort == "due_date" || sort == "created_at" || sort == "priority"
}

func TodoGroupValid(group string) bool {
	return group == "" || group == "status" || group == "assignee" || group == "priority"
}

// ---------- 自定义字段 ----------

const todoFieldColumns = `id, name, type, options, sort, created_at, updated_at`

func scanField(row interface{ Scan(dest ...any) error }) (*model.TodoField, error) {
	f := &model.TodoField{}
	if err := row.Scan(&f.ID, &f.Name, &f.Type, &f.Options, &f.Sort, &f.CreatedAt, &f.UpdatedAt); err != nil {
		return nil, err
	}
	return f, nil
}

func (r *TodoRepo) ListFields(ctx context.Context) ([]model.TodoField, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+todoFieldColumns+" FROM todo_fields ORDER BY sort ASC, id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []model.TodoField{}
	for rows.Next() {
		f, err := scanField(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *f)
	}
	return list, rows.Err()
}

func (r *TodoRepo) GetField(ctx context.Context, id int64) (*model.TodoField, error) {
	return scanField(r.db.QueryRowContext(ctx, "SELECT "+todoFieldColumns+" FROM todo_fields WHERE id = ?", id))
}

func (r *TodoRepo) CreateField(ctx context.Context, f *model.TodoField) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO todo_fields (name, type, options, sort) VALUES (?, ?, ?, ?)",
		f.Name, f.Type, f.Options, f.Sort)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *TodoRepo) UpdateField(ctx context.Context, f *model.TodoField) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE todo_fields SET name = ?, type = ?, options = ?, sort = ? WHERE id = ?",
		f.Name, f.Type, f.Options, f.Sort, f.ID)
	return err
}

func (r *TodoRepo) DeleteField(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM todo_fields WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}
