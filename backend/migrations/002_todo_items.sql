CREATE TABLE IF NOT EXISTS todo_items (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
  title VARCHAR(200) NOT NULL COMMENT '待办事项',
  content TEXT NULL COMMENT '工作内容',
  user_id BIGINT UNSIGNED NULL COMMENT '执行人用户 ID',
  priority TINYINT UNSIGNED NOT NULL DEFAULT 2 COMMENT '优先级：0=P0，1=P1，2=P2，3=P3',
  due_date DATE NULL COMMENT '截止日期',
  is_done TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否完成',
  completed_at DATETIME NULL COMMENT '完成时间',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  deleted_at DATETIME NULL COMMENT '软删除时间',
  PRIMARY KEY (id),
  KEY idx_due_done (due_date, is_done),
  KEY idx_assignee (user_id),
  KEY idx_deleted (deleted_at),
  CONSTRAINT fk_todo_assignee FOREIGN KEY (user_id) REFERENCES sys_users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='待办跟进表';
