package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"

	"chanops/internal/httpx"
	"chanops/internal/model"
	"chanops/internal/repository"
)

// SettingsService AI 提供商 / MCP 配置的业务逻辑。
type SettingsService struct {
	repo *repository.SettingsRepo
}

func NewSettingsService(repo *repository.SettingsRepo) *SettingsService {
	return &SettingsService{repo: repo}
}

// ---------- AI 提供商 ----------

// AIProviderInput 新增 / 修改提供商入参（api_key 留空=修改时保持不变）。
type AIProviderInput struct {
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
	Model   string `json:"model"`
	Active  bool   `json:"active"`
}

func (s *SettingsService) ListAIProviders(ctx context.Context) ([]model.AIProvider, error) {
	rows, err := s.repo.ListAIProviders(ctx)
	if err != nil {
		return nil, err
	}
	view := make([]model.AIProvider, 0, len(rows))
	for _, r := range rows {
		view = append(view, viewAIProvider(r))
	}
	return view, nil
}

func (s *SettingsService) CreateAIProvider(ctx context.Context, in AIProviderInput) (*model.AIProvider, error) {
	name, baseURL, model := normalizeProviderInput(in)
	key := strings.TrimSpace(in.APIKey)

	id, err := s.repo.CreateAIProvider(ctx, name, baseURL, key, model)
	if err != nil {
		return nil, err
	}
	if in.Active {
		if err := s.repo.ActivateAIProvider(ctx, id); err != nil {
			return nil, err
		}
	}
	return s.fetchAIProvider(ctx, id)
}

func (s *SettingsService) UpdateAIProvider(ctx context.Context, id int64, in AIProviderInput) (*model.AIProvider, error) {
	existing, err := s.repo.GetAIProvider(ctx, id)
	if err != nil {
		if isNoRows(err) {
			return nil, httpx.ErrNotFound("AI 提供商不存在")
		}
		return nil, err
	}

	name, baseURL, model := normalizeProviderInput(in)
	key := existing.APIKey
	if k := strings.TrimSpace(in.APIKey); k != "" {
		key = k
	}

	if err := s.repo.UpdateAIProvider(ctx, id, name, baseURL, key, model); err != nil {
		return nil, err
	}
	if in.Active {
		if err := s.repo.ActivateAIProvider(ctx, id); err != nil {
			return nil, err
		}
	}
	return s.fetchAIProvider(ctx, id)
}

func (s *SettingsService) DeleteAIProvider(ctx context.Context, id int64) error {
	existing, err := s.repo.GetAIProvider(ctx, id)
	if err != nil {
		if isNoRows(err) {
			return httpx.ErrNotFound("AI 提供商不存在")
		}
		return err
	}
	if existing.Builtin {
		return httpx.ErrConflict("内置 AI 不能删除")
	}
	// 若删除的是当前使用的提供商，则不再有 active，回落到 config.yaml 兜底。
	return s.repo.DeleteAIProvider(ctx, id)
}

func (s *SettingsService) ActivateAIProvider(ctx context.Context, id int64) (*model.AIProvider, error) {
	if _, err := s.repo.GetAIProvider(ctx, id); err != nil {
		if isNoRows(err) {
			return nil, httpx.ErrNotFound("AI 提供商不存在")
		}
		return nil, err
	}
	if err := s.repo.ActivateAIProvider(ctx, id); err != nil {
		return nil, err
	}
	return s.fetchAIProvider(ctx, id)
}

func (s *SettingsService) fetchAIProvider(ctx context.Context, id int64) (*model.AIProvider, error) {
	row, err := s.repo.GetAIProvider(ctx, id)
	if err != nil {
		return nil, err
	}
	v := viewAIProvider(row)
	return &v, nil
}

func normalizeProviderInput(in AIProviderInput) (name, baseURL, model string) {
	name = strings.TrimSpace(in.Name)
	baseURL = strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	model = strings.TrimSpace(in.Model)
	return name, baseURL, model
}

func viewAIProvider(r repository.AIProviderRow) model.AIProvider {
	tail := ""
	if len(r.APIKey) > 4 {
		tail = r.APIKey[len(r.APIKey)-4:]
	}
	return model.AIProvider{
		ID:         r.ID,
		Name:       r.Name,
		BaseURL:    r.BaseURL,
		Model:      r.Model,
		Builtin:    r.Builtin,
		Active:     r.Active,
		APIKey:     r.APIKey,
		APIKeySet:  r.APIKey != "",
		APIKeyTail: tail,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}
}

// ---------- MCP ----------

// SaveMCPInput 保存 MCP 配置入参。
type SaveMCPInput struct {
	Enabled       bool   `json:"enabled"`
	DefaultAuthor string `json:"default_author"`
}

// GetMCP 读取 MCP 配置。
func (s *SettingsService) GetMCP(ctx context.Context) (model.MCPSettings, error) {
	return s.repo.GetMCP(ctx)
}

// SaveMCP 保存 MCP 配置（鉴权用平台的「Token 管理」里的 token，不再单独存 token）。
func (s *SettingsService) SaveMCP(ctx context.Context, in SaveMCPInput) (model.MCPSettings, error) {
	m := model.MCPSettings{
		Enabled:       in.Enabled,
		DefaultAuthor: strings.TrimSpace(in.DefaultAuthor),
	}
	if err := s.repo.SaveMCP(ctx, m); err != nil {
		return model.MCPSettings{}, err
	}
	return m, nil
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}