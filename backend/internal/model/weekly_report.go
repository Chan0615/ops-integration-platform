package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// 周报状态。
const (
	StatusDraft     = "draft"
	StatusSubmitted = "submitted"
)

// Section 是周报的一个板块（本周工作 / 下周计划 / 风险问题 / 需要协助）。
type Section struct {
	Key   string     `json:"key"`
	Title string     `json:"title"`
	Items []WorkItem `json:"items"`
}

// WorkItem 周报条目。每条保留发生日期，支持一次提交多天内容。
type WorkItem struct {
	Date     string `json:"date"`
	Project  string `json:"project"`
	Type     string `json:"type"`
	Text     string `json:"text"`
	Assignee string `json:"assignee"`
	Status   string `json:"status"`
}

// UnmarshalJSON 兼容旧版直接保存的字符串条目。
func (w *WorkItem) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		w.Text = text
		return nil
	}
	type alias WorkItem
	return json.Unmarshal(data, (*alias)(w))
}

// Sections 是 Section 切片，直接以 JSON 形式落库。
type Sections []Section

// Scan 实现 sql.Scanner，把 JSON 列解析为 Sections。
func (s *Sections) Scan(value any) error {
	if value == nil {
		*s = nil
		return nil
	}
	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("无法解析周报内容类型 %T", value)
	}
	if len(raw) == 0 {
		*s = nil
		return nil
	}
	return json.Unmarshal(raw, s)
}

// Value 实现 driver.Valuer，把 Sections 序列化为 JSON。
func (s Sections) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

// WeeklyReport 周报实体。
type WeeklyReport struct {
	ID          int64    `json:"id"`
	Author      string   `json:"author"`
	WeekStart   string   `json:"week_start"` // 2006-01-02
	WeekEnd     string   `json:"week_end"`   // 2006-01-02
	Title       string   `json:"title"`
	Status      string   `json:"status"`
	Summary     string   `json:"summary"`
	Content     Sections `json:"content"`
	SubmittedAt string   `json:"submitted_at"` // 2006-01-02 15:04:05，未提交为空
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// DefaultSections 返回默认的四个板块。
func DefaultSections() Sections {
	return Sections{
		{Key: "done", Title: "本周工作", Items: []WorkItem{}},
		{Key: "plan", Title: "下周计划", Items: []WorkItem{}},
		{Key: "risk", Title: "风险与问题", Items: []WorkItem{}},
		{Key: "help", Title: "需要协助", Items: []WorkItem{}},
	}
}
