package repository

import (
	"context"
	"database/sql"
	"errors"

	"chanops/internal/model"
)

// SettingsRepo AI / MCP 配置的数据访问。
type SettingsRepo struct {
	db *sql.DB
}

func NewSettingsRepo(db *sql.DB) *SettingsRepo {
	return &SettingsRepo{db: db}
}

// ---------- MCP ----------

// GetMCP 读取 MCP 配置（未配置时返回零值）。
func (r *SettingsRepo) GetMCP(ctx context.Context) (model.MCPSettings, error) {
	s := model.MCPSettings{}
	var enabled int
	err := r.db.QueryRowContext(ctx,
		"SELECT enabled, default_author FROM mcp_settings WHERE id = 1",
	).Scan(&enabled, &s.DefaultAuthor)
	if errors.Is(err, sql.ErrNoRows) {
		return s, nil
	}
	s.Enabled = enabled != 0
	return s, err
}

// SaveMCP 保存 MCP 配置。
func (r *SettingsRepo) SaveMCP(ctx context.Context, s model.MCPSettings) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO mcp_settings (id, enabled, default_author) VALUES (1, ?, ?)
		 ON DUPLICATE KEY UPDATE enabled = VALUES(enabled), default_author = VALUES(default_author)`,
		s.Enabled, s.DefaultAuthor,
	)
	return err
}

// ---------- AI Provider ----------

// AIProviderRow AI 提供商的数据库行（api_key 明文，仅服务端使用）。
type AIProviderRow struct {
	ID        int64
	Name      string
	BaseURL   string
	APIKey    string
	Model     string
	Builtin   bool
	Active    bool
	CreatedAt string
	UpdatedAt string
}

const aiProviderColumns = `id, name, base_url, api_key, model, builtin, active, created_at, updated_at`

func scanAIProvider(row interface{ Scan(dest ...any) error }) (AIProviderRow, error) {
	var p AIProviderRow
	var builtin, active int
	if err := row.Scan(
		&p.ID, &p.Name, &p.BaseURL, &p.APIKey, &p.Model, &builtin, &active, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return p, err
	}
	p.Builtin = builtin != 0
	p.Active = active != 0
	return p, nil
}

// ListAIProviders 列出全部 AI 提供商（内置在前）。
func (r *SettingsRepo) ListAIProviders(ctx context.Context) ([]AIProviderRow, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT "+aiProviderColumns+" FROM ai_providers ORDER BY builtin DESC, id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []AIProviderRow{}
	for rows.Next() {
		p, err := scanAIProvider(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// GetAIProvider 按主键查询。
func (r *SettingsRepo) GetAIProvider(ctx context.Context, id int64) (AIProviderRow, error) {
	row := r.db.QueryRowContext(ctx,
		"SELECT "+aiProviderColumns+" FROM ai_providers WHERE id = ?", id)
	return scanAIProvider(row)
}

// CreateAIProvider 新建提供商。
func (r *SettingsRepo) CreateAIProvider(ctx context.Context, name, baseURL, apiKey, model string) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO ai_providers (name, base_url, api_key, model, builtin, active) VALUES (?, ?, ?, ?, 0, 0)",
		name, baseURL, apiKey, model)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateAIProvider 更新提供商（builtin/active 不变）。
func (r *SettingsRepo) UpdateAIProvider(ctx context.Context, id int64, name, baseURL, apiKey, model string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ai_providers SET name = ?, base_url = ?, api_key = ?, model = ? WHERE id = ?",
		name, baseURL, apiKey, model, id)
	return err
}

// DeleteAIProvider 删除提供商。
func (r *SettingsRepo) DeleteAIProvider(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ai_providers WHERE id = ?", id)
	return err
}

// ActivateAIProvider 把指定提供商设为当前使用（其余置为不启用）。
func (r *SettingsRepo) ActivateAIProvider(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "UPDATE ai_providers SET active = 0"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE ai_providers SET active = 1 WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

// FindActiveAIProvider 查询当前使用的提供商（无则返回错误 ErrNoRows）。
func (r *SettingsRepo) FindActiveAIProvider(ctx context.Context) (AIProviderRow, error) {
	row := r.db.QueryRowContext(ctx,
		"SELECT "+aiProviderColumns+" FROM ai_providers WHERE active = 1 LIMIT 1")
	return scanAIProvider(row)
}