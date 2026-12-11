package model

// 自定义字段类型。
const (
	FieldText   = "text"   // 单行文本
	FieldURL    = "url"    // 链接
	FieldImage  = "image"  // 图片（存 URL）
	FieldSelect = "select" // 单选（选项逗号分隔）
)

// TodoField 待办自定义字段定义。
type TodoField struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Options   string `json:"options"` // select 类型的选项，逗号分隔
	Sort      int    `json:"sort"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// TodoItem 待办跟进事项。
// Status 与 OverdueDays 都由查询时根据 is_done / due_date 派生，不落库。
type TodoItem struct {
	ID           int64             `json:"id"`
	Title        string            `json:"title"`
	Content      string            `json:"content"`
	Assignee     string            `json:"assignee"`
	UserID       *int64            `json:"user_id"`
	AssigneeName string            `json:"assignee_name"`
	Priority     int               `json:"priority"`
	DueDate      string            `json:"due_date"`
	IsDone       bool              `json:"is_done"`
	CompletedAt  string            `json:"completed_at"`
	Status       string            `json:"status"` // pending / done / overdue
	OverdueDays  *int64            `json:"overdue_days"`
	Extra        map[string]string `json:"extra"` // 自定义字段值，key 为字段 ID 的字符串
	CreatedAt    string            `json:"created_at"`
	UpdatedAt    string            `json:"updated_at"`
}
