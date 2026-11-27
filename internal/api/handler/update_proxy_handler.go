package handler

import (
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"dst-admin-go/internal/service/updateproxy"

	"github.com/gin-gonic/gin"
)

//go:embed update_proxy.html
var updateProxyPage []byte

func RegisterUpdateProxyRoutes(router *gin.RouterGroup) {
	group := router.Group("/api/settings/update-proxy")
	group.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "no-referrer")
		c.Next()
	})
	group.GET("/page", func(c *gin.Context) {
		c.Header("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		c.Data(http.StatusOK, "text/html; charset=utf-8", updateProxyPage)
	})
	group.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, updateproxy.CurrentStatus())
	})
	group.PUT("", putUpdateProxy)
}

func putUpdateProxy(c *gin.Context) {
	mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	// Requiring a custom header prevents cross-origin form submissions; this route does not allow CORS.
	if mediaType != "application/json" || c.GetHeader("X-DST-Settings") != "update-proxy" ||
		c.GetHeader("Sec-Fetch-Site") == "cross-site" {
		c.JSON(http.StatusForbidden, gin.H{"error": "请从面板设置页提交"})
		return
	}
	var selection updateproxy.Selection
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&selection); err != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的代理设置"})
		return
	}
	if err := updateproxy.SaveSelection(selection); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updateproxy.CurrentStatus())
}
