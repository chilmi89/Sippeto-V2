package controller_database_browser

import (
	"net/http"
	"strconv"
	"strings"

	"backend-golang/internal/modular/database_browser/service_database_browser"

	"github.com/gin-gonic/gin"
)

type DatabaseBrowserController struct {
	svc service_database_browser.DatabaseBrowserService
}

func NewDatabaseBrowserController(svc service_database_browser.DatabaseBrowserService) *DatabaseBrowserController {
	return &DatabaseBrowserController{svc: svc}
}

func parseMask(c *gin.Context) bool {
	raw := strings.ToLower(strings.TrimSpace(c.DefaultQuery("mask", "1")))
	return raw != "0" && raw != "false" && raw != "no"
}

func (ctrl *DatabaseBrowserController) GetTables(c *gin.Context) {
	res, err := ctrl.svc.GetTables(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil metadata database"})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (ctrl *DatabaseBrowserController) GetTableRows(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	res, err := ctrl.svc.GetTableRows(c.Request.Context(), c.Param("table"), page, limit, parseMask(c))
	if err != nil {
		if strings.Contains(err.Error(), "tidak valid") || strings.Contains(err.Error(), "tidak ditemukan") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data tabel"})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (ctrl *DatabaseBrowserController) ExportExcel(c *gin.Context) {
	f, err := ctrl.svc.BuildExcel(c.Request.Context(), strings.TrimSpace(c.Query("table")), parseMask(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	defer f.Close()

	prefix := "sippeto_database"
	if table := strings.TrimSpace(c.Query("table")); table != "" {
		prefix = "sippeto_" + table
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", `attachment; filename="`+service_database_browser.ExportFilename(prefix)+`"`)
	c.Header("Cache-Control", "no-store")

	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menulis file Excel"})
	}
}
