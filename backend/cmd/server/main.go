package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"chanops/internal/config"
	"chanops/internal/database"
	"chanops/internal/handler"
	"chanops/internal/repository"
	"chanops/internal/service"
)

// resolveConfigPath 未显式指定 -config 时，自动在当前目录、上级等位置查找 config.yaml。
func resolveConfigPath(path string) string {
	if path != "config.yaml" {
		return path
	}
	for _, candidate := range []string{
		"config.yaml",
		filepath.Join("..", "config.yaml"),
		filepath.Join("..", "..", "config.yaml"),
	} {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "config.yaml"
}

func main() {
	cfgPath := flag.String("config", "config.yaml", "配置文件路径")
	flag.Parse()

	cfg, err := config.Load(resolveConfigPath(*cfgPath))
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if err := database.EnsureDatabase(cfg.Database); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("迁移表结构失败: %v", err)
	}

	weeklyRepo := repository.NewWeeklyReportRepo(db)
	dailyRepo := repository.NewDailyRepo(db)
	settingsRepo := repository.NewSettingsRepo(db)
	sysRepo := repository.NewSysRepo(db)

	weeklySvc := service.NewWeeklyReportService(weeklyRepo, dailyRepo)
	dailySvc := service.NewDailyService(dailyRepo, sysRepo)
	settingsSvc := service.NewSettingsService(settingsRepo)
	aiSvc := service.NewAIService(settingsRepo, cfg.AI)
	sysSvc := service.NewSysService(sysRepo)
	authSvc := service.NewAuthService(sysRepo, cfg.LDAP)
	todoSvc := service.NewTodoService(repository.NewTodoRepo(db), sysRepo)
	router := handler.NewRouter(weeklySvc, settingsSvc, aiSvc, dailySvc, settingsRepo, sysRepo, sysSvc, authSvc, todoSvc)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("CHANOPS backend listening on http://%s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
