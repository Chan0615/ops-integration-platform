package handler

import (
	"log"
	"net/http"
	"os"
	"time"

	"chanops/internal/httpx"
	"chanops/internal/mcp"
	aiModule "chanops/internal/modules/ai"
	authModule "chanops/internal/modules/auth"
	"chanops/internal/modules/daily"
	settingsModule "chanops/internal/modules/settings"
	sysModule "chanops/internal/modules/sys"
	"chanops/internal/modules/todo"
	weeklyReport "chanops/internal/modules/weekly_report"
	"chanops/internal/repository"
	"chanops/internal/service"
)

// NewRouter 组装路由并套上公共中间件。
func NewRouter(
	weeklyReportService *service.WeeklyReportService,
	settingsService *service.SettingsService,
	aiService *service.AIService,
	dailyService *service.DailyService,
	settingsRepo *repository.SettingsRepo,
	sysRepo *repository.SysRepo,
	sysService *service.SysService,
	authService *service.AuthService,
	todoService *service.TodoService,
) http.Handler {
	wr := weeklyReport.NewHandler(weeklyReportService)
	settingsH := settingsModule.NewHandler(settingsService)
	aiH := aiModule.NewHandler(aiService)
	sysH := sysModule.NewHandler(sysService)
	authH := authModule.NewHandler(authService)
	dailyH := daily.NewHandler(dailyService, weeklyReportService)
	mcpSrv := mcp.NewServer(weeklyReportService, dailyService, aiService, settingsRepo, sysRepo)

	// 需要登录的接口
	api := http.NewServeMux()
	todos := todo.NewHandler(todoService)
	api.HandleFunc("GET /api/v1/todos", todos.List)
	api.HandleFunc("GET /api/v1/todos/stats", todos.Stats)
	api.HandleFunc("POST /api/v1/todos", todos.Create)
	api.HandleFunc("PUT /api/v1/todos/{id}", todos.Update)
	api.HandleFunc("PATCH /api/v1/todos/{id}/done", todos.Done)
	api.HandleFunc("DELETE /api/v1/todos/{id}", todos.Delete)
	api.HandleFunc("GET /api/v1/todos/fields", todos.ListFields)
	api.HandleFunc("POST /api/v1/todos/fields", todos.CreateField)
	api.HandleFunc("PUT /api/v1/todos/fields/{id}", todos.UpdateField)
	api.HandleFunc("DELETE /api/v1/todos/fields/{id}", todos.DeleteField)
	api.HandleFunc("GET /api/v1/daily-entries", dailyH.List)
	api.HandleFunc("POST /api/v1/daily-entries", dailyH.ReplaceWeek)
	api.HandleFunc("DELETE /api/v1/daily-entries/{id}", dailyH.Delete)

	api.HandleFunc("GET /api/v1/weekly-report", wr.List)
	api.HandleFunc("GET /api/v1/weekly-report/authors", wr.Authors)
	api.HandleFunc("GET /api/v1/weekly-report/stats", wr.Stats)
	api.HandleFunc("GET /api/v1/weekly-report/{id}", wr.Get)
	api.HandleFunc("POST /api/v1/weekly-report", wr.Create)
	api.HandleFunc("POST /api/v1/weekly-report/generate", wr.Generate)
	api.HandleFunc("PUT /api/v1/weekly-report/{id}", wr.Update)
	api.HandleFunc("POST /api/v1/weekly-report/{id}/submit", wr.Submit)
	api.HandleFunc("POST /api/v1/weekly-report/{id}/withdraw", wr.Withdraw)
	api.HandleFunc("DELETE /api/v1/weekly-report/{id}", wr.Delete)

	api.HandleFunc("GET /api/v1/settings/ai/providers", settingsH.ListProviders)
	api.HandleFunc("POST /api/v1/settings/ai/providers", settingsH.CreateProvider)
	api.HandleFunc("PUT /api/v1/settings/ai/providers/{id}", settingsH.UpdateProvider)
	api.HandleFunc("DELETE /api/v1/settings/ai/providers/{id}", settingsH.DeleteProvider)
	api.HandleFunc("POST /api/v1/settings/ai/providers/{id}/activate", settingsH.ActivateProvider)
	api.HandleFunc("GET /api/v1/settings/mcp", settingsH.GetMCP)
	api.HandleFunc("PUT /api/v1/settings/mcp", settingsH.SaveMCP)

	api.HandleFunc("POST /api/v1/ai/summarize", aiH.Summarize)
	api.HandleFunc("POST /api/v1/ai/summarize-structured", aiH.SummarizeStructured)

	api.HandleFunc("GET /api/v1/system/users", sysH.ListUsers)
	api.HandleFunc("POST /api/v1/system/users", sysH.CreateUser)
	api.HandleFunc("PUT /api/v1/system/users/{id}", sysH.UpdateUser)
	api.HandleFunc("DELETE /api/v1/system/users/{id}", sysH.DeleteUser)
	api.HandleFunc("GET /api/v1/system/users/{id}/roles", sysH.GetUserRoles)
	api.HandleFunc("PUT /api/v1/system/users/{id}/roles", sysH.SetUserRoles)
	api.HandleFunc("GET /api/v1/system/users/{id}/permissions", sysH.GetUserPermissions)
	api.HandleFunc("GET /api/v1/system/roles", sysH.ListRoles)
	api.HandleFunc("POST /api/v1/system/roles", sysH.CreateRole)
	api.HandleFunc("PUT /api/v1/system/roles/{id}", sysH.UpdateRole)
	api.HandleFunc("DELETE /api/v1/system/roles/{id}", sysH.DeleteRole)
	api.HandleFunc("GET /api/v1/system/roles/{id}/permissions", sysH.GetRolePermissions)
	api.HandleFunc("PUT /api/v1/system/roles/{id}/permissions", sysH.SetRolePermissions)
	api.HandleFunc("GET /api/v1/system/menus", sysH.ListMenus)
	api.HandleFunc("POST /api/v1/system/menus", sysH.CreateMenu)
	api.HandleFunc("PUT /api/v1/system/menus/{id}", sysH.UpdateMenu)
	api.HandleFunc("DELETE /api/v1/system/menus/{id}", sysH.DeleteMenu)
	api.HandleFunc("GET /api/v1/system/tokens", sysH.ListTokens)
	api.HandleFunc("POST /api/v1/system/tokens", sysH.CreateToken)
	api.HandleFunc("PUT /api/v1/system/tokens/{id}", sysH.UpdateToken)
	api.HandleFunc("DELETE /api/v1/system/tokens/{id}", sysH.DeleteToken)

	api.HandleFunc("GET /api/v1/system/projects", sysH.ListProjects)
	api.HandleFunc("POST /api/v1/system/projects", sysH.CreateProject)
	api.HandleFunc("PUT /api/v1/system/projects/{id}", sysH.UpdateProject)
	api.HandleFunc("DELETE /api/v1/system/projects/{id}", sysH.DeleteProject)

	api.HandleFunc("GET /api/v1/auth/me", authH.Me)
	api.HandleFunc("POST /api/v1/auth/logout", authH.Logout)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /api/v1/health", health)
	mux.HandleFunc("POST /api/v1/auth/login", authH.Login)
	mux.HandleFunc("POST /api/v1/auth/check", authH.CheckUser)
	mux.Handle("GET /mcp", mcpSrv)
	mux.Handle("POST /mcp", mcpSrv)
	mux.Handle("/api/v1/", authMiddleware(sysRepo, api))

	// 生产部署：设置 OPS_STATIC_DIR 指向前端构建产物目录时，由后端托管前端（SPA fallback）。
	if dir := os.Getenv("OPS_STATIC_DIR"); dir != "" {
		mux.Handle("/", spaHandler(dir))
	}

	return withMiddleware(mux)
}

func authMiddleware(sysRepo *repository.SysRepo, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := authModule.BearerToken(r.Header.Get("Authorization"))
		if !ok || token == "" {
			httpx.WriteJSON(w, http.StatusUnauthorized, http.StatusUnauthorized, "未登录", nil)
			return
		}
		u, err := sysRepo.FindUserBySessionToken(r.Context(), token)
		if err != nil {
			httpx.WriteJSON(w, http.StatusUnauthorized, http.StatusUnauthorized, "会话已失效，请重新登录", nil)
			return
		}
		next.ServeHTTP(w, httpx.WithUser(r, u))
	})
}

func health(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, 0, "ok", map[string]any{
		"service": "chanops",
		"time":    time.Now().Format(time.RFC3339),
	})
}

func withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 简单的 CORS 与预检处理。
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept, Mcp-Session-Id")
		w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
		log.Printf("%s %s %s %s", r.RemoteAddr, r.Method, r.URL.Path, time.Since(start))
	})
}
