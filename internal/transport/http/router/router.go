package router

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	appauth "github.com/hkizilbulak/haradan-be/internal/application/auth"
	"github.com/hkizilbulak/haradan-be/internal/transport/http/generated"
	"github.com/hkizilbulak/haradan-be/internal/transport/http/handler"
	"github.com/hkizilbulak/haradan-be/internal/transport/http/middleware"
	"github.com/hkizilbulak/haradan-be/internal/transport/http/middleware/authn"
)

const APIBasePath = "/api"

// Options configures optional router dependencies.
type Options struct {
	AuthService        *appauth.Service
	CORSAllowedOrigins []string
	CORSAllowLoopback  bool
}

// New builds the Gin engine with foundation middleware and OpenAPI routes.
func New(server generated.ServerInterface, logger *slog.Logger, opts ...Options) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(requestLogger(logger))

	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	r.Use(middleware.CORSWithLoopback(opt.CORSAllowedOrigins, opt.CORSAllowLoopback))
	if opt.AuthService != nil {
		protected := make([]authn.ProtectedRoute, 0,
			len(authn.AccountSessionProtectedRoutes)+len(authn.AdvertOwnerProtectedRoutes)+
				len(authn.MediaProtectedRoutes)+len(authn.FavoritesProtectedRoutes)+
				len(authn.AdvertModerationProtectedRoutes)+len(authn.PackagingAdminProtectedRoutes)+
				len(authn.AdvertUrgentProtectedRoutes)+len(authn.NotificationInboxProtectedRoutes)+
				len(authn.BannerAdminProtectedRoutes)+len(authn.AdminUserProtectedRoutes)+
				len(authn.TJKAdminProtectedRoutes)+len(authn.CatalogAdminProtectedRoutes)+
				len(authn.MediaAdminProtectedRoutes)+len(authn.AdvertCommentProtectedRoutes)+
				len(authn.StudFarmAdminProtectedRoutes)+len(authn.AdminCommentProtectedRoutes)+
				len(authn.CouponAdminProtectedRoutes)+len(authn.CommunicationTemplateProtectedRoutes)+
				len(authn.BankAccountAdminProtectedRoutes)+len(authn.CatalogDynamicAdminProtectedRoutes)+
				len(authn.AIProtectedRoutes))
		protected = append(protected, authn.AccountSessionProtectedRoutes...)
		protected = append(protected, authn.AdvertOwnerProtectedRoutes...)
		protected = append(protected, authn.MediaProtectedRoutes...)
		protected = append(protected, authn.FavoritesProtectedRoutes...)
		protected = append(protected, authn.AdvertModerationProtectedRoutes...)
		protected = append(protected, authn.PackagingAdminProtectedRoutes...)
		protected = append(protected, authn.BannerAdminProtectedRoutes...)
		protected = append(protected, authn.AdvertUrgentProtectedRoutes...)
		protected = append(protected, authn.NotificationInboxProtectedRoutes...)
		protected = append(protected, authn.AdminUserProtectedRoutes...)
		protected = append(protected, authn.TJKAdminProtectedRoutes...)
		protected = append(protected, authn.CatalogAdminProtectedRoutes...)
		protected = append(protected, authn.MediaAdminProtectedRoutes...)
		protected = append(protected, authn.AdvertCommentProtectedRoutes...)
		protected = append(protected, authn.StudFarmAdminProtectedRoutes...)
		protected = append(protected, authn.AdminCommentProtectedRoutes...)
		protected = append(protected, authn.CouponAdminProtectedRoutes...)
		protected = append(protected, authn.CommunicationTemplateProtectedRoutes...)
		protected = append(protected, authn.BankAccountAdminProtectedRoutes...)
		protected = append(protected, authn.CatalogDynamicAdminProtectedRoutes...)
		protected = append(protected, authn.AIProtectedRoutes...)
		r.Use(authn.Selective(opt.AuthService, logger, protected))
		r.Use(authn.OptionalSelective(opt.AuthService, logger, authn.PublicFavoriteEnrichmentRoutes))
	}

	generated.RegisterHandlersWithOptions(r, server, generated.GinServerOptions{
		BaseURL:      APIBasePath,
		ErrorHandler: generatedParseErrorHandler(logger),
	})
	if hs, ok := server.(interface{ PutMediaAssetContent(*gin.Context) }); ok {
		r.PUT(APIBasePath+"/v1/media/assets/:assetId/content", hs.PutMediaAssetContent)
	}
	if hs, ok := server.(interface {
		PublishAdvert(*gin.Context, generated.AdvertIdPath)
	}); ok {
		r.POST(APIBasePath+"/v1/me/adverts/:advertId/publish", func(c *gin.Context) {
			rawID := c.Param("advertId")
			val, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid advert id"})
				return
			}
			hs.PublishAdvert(c, generated.AdvertIdPath(val))
		})
	}
	if hs, ok := server.(interface {
		GetAdvertUrgent(*gin.Context, generated.AdvertIdPath)
	}); ok {
		r.GET(APIBasePath+"/v1/adverts/:advertId/urgent", func(c *gin.Context) {
			rawID := c.Param("advertId")
			val, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid advert id"})
				return
			}
			hs.GetAdvertUrgent(c, generated.AdvertIdPath(val))
		})
	}
	if hs, ok := server.(interface {
		ListBundleAdverts(*gin.Context)
	}); ok {
		r.GET(APIBasePath+"/v1/adverts/bundle/:bundleId", hs.ListBundleAdverts)
	}
	if hs, ok := server.(interface {
		UpdateAdvertAdmin(*gin.Context, generated.AdvertIdPath)
	}); ok {
		r.PATCH(APIBasePath+"/v1/admin/adverts/:advertId", func(c *gin.Context) {
			rawID := c.Param("advertId")
			val, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid advert id"})
				return
			}
			hs.UpdateAdvertAdmin(c, generated.AdvertIdPath(val))
		})
	}
	if hs, ok := server.(interface {
		GetBundleAdvertsAdmin(*gin.Context)
	}); ok {
		r.GET(APIBasePath+"/v1/admin/adverts/bundle/:bundleId", hs.GetBundleAdvertsAdmin)
	}
	if rs, ok := server.(interface{ RegisterCouponRoutes(gin.IRouter) }); ok {
		rs.RegisterCouponRoutes(r.Group(APIBasePath))
	}
	if rs, ok := server.(interface{ RegisterAdminCampaignRoutes(gin.IRouter) }); ok {
		rs.RegisterAdminCampaignRoutes(r.Group(APIBasePath))
	}
	if rs, ok := server.(interface{ RegisterPayTRRoutes(gin.IRouter) }); ok {
		rs.RegisterPayTRRoutes(r.Group(APIBasePath))
	}
	if rs, ok := server.(interface{ RegisterAdminCommentRoutes(gin.IRouter) }); ok {
		rs.RegisterAdminCommentRoutes(r.Group(APIBasePath))
	}
	if rs, ok := server.(interface{ RegisterCatalogDynamicRoutes(gin.IRouter) }); ok {
		rs.RegisterCatalogDynamicRoutes(r.Group(APIBasePath))
	}
	if rs, ok := server.(interface{ RegisterAIRoutes(gin.IRouter) }); ok {
		rs.RegisterAIRoutes(r.Group(APIBasePath))
	}
	if rs, ok := server.(interface{ RegisterHorseRoutes(gin.IRouter) }); ok {
		rs.RegisterHorseRoutes(r.Group(APIBasePath))
	}
	return r
}

// NewFoundation constructs a router with the foundation server and dependency checker.
// Geo and Catalog services are nil in foundation-only tests; those ops stay 501.
func NewFoundation(logger *slog.Logger, deps handler.DependencyChecker) *gin.Engine {
	return New(handler.NewServer(logger, deps, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil), logger)
}

func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(start).String(),
			"request_id", middleware.RequestIDFromContext(c.Request.Context()),
		)
	}
}

// CountOpenAPIRoutes returns the number of routes registered for OpenAPI operations.
func CountOpenAPIRoutes(engine *gin.Engine) int {
	count := 0
	for _, route := range engine.Routes() {
		if route.Path == "" ||
			strings.HasPrefix(route.Path, APIBasePath+"/v1/catalog/dynamic") ||
			strings.HasPrefix(route.Path, APIBasePath+"/v1/coupons") ||
			strings.HasPrefix(route.Path, APIBasePath+"/v1/admin/coupons") ||
			strings.HasPrefix(route.Path, APIBasePath+"/v1/admin/comments") ||
			strings.HasPrefix(route.Path, APIBasePath+"/v1/paytr") ||
			strings.HasPrefix(route.Path, APIBasePath+"/v1/ai/") ||
			strings.HasPrefix(route.Path, APIBasePath+"/v1/me/adverts/:advertId/paytr/") ||
			route.Path == APIBasePath+"/payments/paymentNotify" ||
			route.Path == APIBasePath+"/payment/paymentNotify" ||
			strings.HasPrefix(route.Path, APIBasePath+"/v1/tjk") ||
			(route.Method == http.MethodPut && route.Path == APIBasePath+"/v1/media/assets/:assetId/content") ||
			(route.Method == http.MethodGet && route.Path == APIBasePath+"/v1/adverts/:advertId/urgent") ||
			(route.Method == http.MethodGet && route.Path == APIBasePath+"/v1/adverts/bundle/:bundleId") ||
			(route.Method == http.MethodPost && route.Path == APIBasePath+"/v1/me/adverts/:advertId/publish") ||
			(route.Method == http.MethodPatch && route.Path == APIBasePath+"/v1/admin/adverts/:advertId") ||
			(route.Method == http.MethodGet && route.Path == APIBasePath+"/v1/admin/adverts/bundle/:bundleId") ||
			(route.Method == http.MethodDelete && route.Path == APIBasePath+"/v1/admin/campaigns/:campaignId") ||
			(route.Method == http.MethodGet && route.Path == APIBasePath+"/v1/campaigns") {
			continue
		}
		count++
	}
	return count
}
