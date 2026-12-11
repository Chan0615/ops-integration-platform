package model

// AIProvider 一个 AI（OpenAI 兼容）提供商配置。
// 内置（Builtin=true）为项目预置，用户可编辑但不能删除；用户自建可增删改。
type AIProvider struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	BaseURL    string `json:"base_url"`
	Model      string `json:"model"`
	Builtin    bool   `json:"builtin"`
	Active     bool   `json:"active"`
	APIKey     string `json:"api_key"` // 完整 Key（平台内部页面使用）
	APIKeySet  bool   `json:"api_key_set"`
	APIKeyTail string `json:"api_key_tail"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// MCPSettings 平台级 MCP 配置，单例 id=1。
type MCPSettings struct {
	Enabled       bool   `json:"enabled"`
	DefaultAuthor string `json:"default_author"`
}