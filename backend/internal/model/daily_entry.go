package model

// DailyEntry 日报条目：某用户某一天的一条工作记录。
type DailyEntry struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	EntryDate string `json:"entry_date"` // YYYY-MM-DD
	Project   string `json:"project"`
	Type      string `json:"type"`
	Text      string `json:"text"`
	Assignee  string `json:"assignee"`
	Status    string `json:"status"`
	Source    string `json:"source"` // manual / ai / mcp
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}