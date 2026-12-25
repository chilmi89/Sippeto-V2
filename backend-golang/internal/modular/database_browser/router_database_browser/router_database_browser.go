package router_database_browser

import (
	"backend-golang/internal/middleware"
	"backend-golang/internal/modular/database_browser/controller_database_browser"
	"backend-golang/internal/modular/database_browser/repository_database_browser"
	"backend-golang/internal/modular/database_browser/service_database_browser"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
)

func SetupRouter(r *gin.Engine, db *bun.DB) {
	repo := repository_database_browser.NewDatabaseBrowserRepository(db)
	svc := service_database_browser.NewDatabaseBrowserService(repo)
	ctrl := controller_database_browser.NewDatabaseBrowserController(svc)

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	api.Use(middleware.RequireRole("ADMIN"))
	{
		api.GET("/admin/database/tables", ctrl.GetTables)
		api.GET("/admin/database/tables/:table", ctrl.GetTableRows)
		api.GET("/admin/database/export", ctrl.ExportExcel)
	}
}
