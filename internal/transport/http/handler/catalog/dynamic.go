package catalog

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/hkizilbulak/haradan-be/internal/application/authz"
	"github.com/hkizilbulak/haradan-be/internal/domain/apperr"
	"github.com/hkizilbulak/haradan-be/internal/transport/http/middleware/authctx"
)

const maxDynamicCatalogBytes = 5 << 20 // 5 MiB

var (
	dynamicMu   sync.RWMutex
	dynamicData json.RawMessage
)

// RegisterDynamicRoutes registers the dynamic catalog synchronization routes.
func (h *Handler) RegisterDynamicRoutes(rg gin.IRouter) {
	rg.GET("/v1/catalog/dynamic", func(c *gin.Context) {
		dynamicMu.RLock()
		defer dynamicMu.RUnlock()
		if len(dynamicData) == 0 {
			c.JSON(http.StatusOK, gin.H{"categories": []any{}, "categoryProperties": []any{}})
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", dynamicData)
	})

	updateDynamic := func(c *gin.Context) {
		principal, ok := authctx.PrincipalFromContext(c.Request.Context())
		if !ok {
			h.respond(c, h.logger, apperr.Unauthenticated(apperr.CodeUnauthenticated, "Kimlik doğrulama gerekli."))
			return
		}
		if err := authz.RequireAdminBO(principal); err != nil {
			h.respond(c, h.logger, err)
			return
		}
		limited := http.MaxBytesReader(c.Writer, c.Request.Body, maxDynamicCatalogBytes)
		raw, err := io.ReadAll(limited)
		if err != nil || len(raw) == 0 || !json.Valid(raw) {
			h.respond(c, h.logger, apperr.Validation("Geçersiz katalog verisi."))
			return
		}
		dynamicMu.Lock()
		dynamicData = make([]byte, len(raw))
		copy(dynamicData, raw)
		dynamicMu.Unlock()

		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}

	rg.POST("/v1/catalog/dynamic", updateDynamic)
	rg.PUT("/v1/catalog/dynamic", updateDynamic)
}
