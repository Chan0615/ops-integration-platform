package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

// 一次性初始化脚本：以管理员身份连接 MySQL，执行 migrations 下的 SQL，
// 完成库、账号、授权和建表。幂等，可重复执行。
func main() {
	host := flag.String("host", "192.168.234.129", "MySQL 地址")
	port := flag.Int("port", 3306, "MySQL 端口")
	user := flag.String("user", "root", "管理员账号")
	password := flag.String("password", "", "管理员密码")
	file := flag.String("file", "migrations/001_init.sql", "SQL 文件路径")
	flag.Parse()

	if *password == "" {
		log.Fatal("必须通过 -password 传入管理员密码")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&loc=Local&timeout=5s",
		*user, *password, *host, *port)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("打开连接失败: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("连接 MySQL 失败: %v", err)
	}

	raw, err := os.ReadFile(*file)
	if err != nil {
		log.Fatalf("读取 SQL 文件失败: %v", err)
	}

	for i, stmt := range splitStatements(string(raw)) {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			log.Fatalf("第 %d 条语句执行失败: %v\n%s", i+1, err, preview(stmt))
		}
		log.Printf("已执行 %d: %s", i+1, preview(stmt))
	}
	log.Println("初始化完成")
}

// splitStatements 按分号切分 SQL，忽略注释与字符串内的分号。
func splitStatements(sqlText string) []string {
	var stmts []string
	var buf []byte
	inSingle, inDouble, inBlock := false, false, false
	runes := []rune(sqlText)

	for i := 0; i < len(runes); i++ {
		c := runes[i]

		if inBlock {
			if c == '*' && i+1 < len(runes) && runes[i+1] == '/' {
				inBlock = false
				i++
			}
			continue
		}
		if inSingle {
			buf = append(buf, string(c)...)
			if c == '\\' && i+1 < len(runes) {
				buf = append(buf, string(runes[i+1])...)
				i++
			} else if c == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			buf = append(buf, string(c)...)
			if c == '\\' && i+1 < len(runes) {
				buf = append(buf, string(runes[i+1])...)
				i++
			} else if c == '"' {
				inDouble = false
			}
			continue
		}

		switch {
		case c == '\'':
			inSingle = true
			buf = append(buf, string(c)...)
		case c == '"':
			inDouble = true
			buf = append(buf, string(c)...)
		case c == '-' && i+1 < len(runes) && runes[i+1] == '-':
			// 行注释
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
		case c == '#':
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(runes) && runes[i+1] == '*':
			inBlock = true
			i++
		case c == ';':
			stmts = append(stmts, string(buf))
			buf = buf[:0]
		default:
			buf = append(buf, string(c)...)
		}
	}
	if len(strings.TrimSpace(string(buf))) > 0 {
		stmts = append(stmts, string(buf))
	}
	return stmts
}

func preview(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 80 {
		return s[:80] + "..."
	}
	return s
}