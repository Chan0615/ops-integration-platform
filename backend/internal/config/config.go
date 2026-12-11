package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 对应根目录 config.yaml。
type Config struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	AI       AI       `yaml:"ai"`
	LDAP     string   `yaml:"ldap"` // LDAP HTTP API 地址，为空则禁用域账号登录
}

type Server struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

// AI 是平台级 AI（OpenAI 兼容）配置的默认值，可被「系统设置 → AI 配置」页面覆盖。
type AI struct {
	BaseURL string `yaml:"base_url"`
	APIKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
}

type Database struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"database"`
	Charset  string `yaml:"charset"`
}

// Load 读取并解析配置文件，补全默认值。
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(b, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	cfg.applyDefaults()
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Server.Host == "" {
		c.Server.Host = "0.0.0.0"
	}
	if c.Server.Port == 0 {
		c.Server.Port = 8082
	}
	if c.Database.Host == "" {
		c.Database.Host = "127.0.0.1"
	}
	if c.Database.Port == 0 {
		c.Database.Port = 3306
	}
	if c.Database.User == "" {
		c.Database.User = "ops_integration"
	}
	if c.Database.Name == "" {
		c.Database.Name = "ops_integration"
	}
	if c.Database.Charset == "" {
		c.Database.Charset = "utf8mb4"
	}
}