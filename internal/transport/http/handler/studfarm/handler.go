package studfarm

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/hkizilbulak/haradan-be/internal/application/authz"
	"github.com/hkizilbulak/haradan-be/internal/domain/apperr"
	domainstudfarm "github.com/hkizilbulak/haradan-be/internal/domain/studfarm"
	"github.com/hkizilbulak/haradan-be/internal/transport/http/generated"
	"github.com/hkizilbulak/haradan-be/internal/transport/http/middleware/authctx"
)

type respondErrorFunc func(c *gin.Context, logger *slog.Logger, err error)

// Handler handles stud farm HTTP operations.
type Handler struct {
	svc          domainstudfarm.Service
	logger       *slog.Logger
	respondError respondErrorFunc
}

// NewHandler creates a new stud farm handler.
func NewHandler(svc domainstudfarm.Service, logger *slog.Logger, respondError respondErrorFunc) *Handler {
	return &Handler{
		svc:          svc,
		logger:       logger,
		respondError: respondError,
	}
}

// ListStudFarms implements generated.ServerInterface.
func (h *Handler) ListStudFarms(c *gin.Context, params generated.ListStudFarmsParams) {
	if !h.requireAdminOrCallCenterBO(c) {
		return
	}

	var cursor *string
	if params.Cursor != nil {
		cursor = params.Cursor
	}

	limit := 20
	if params.Limit != nil {
		limit = *params.Limit
	}

	offset := 0
	if oStr := strings.TrimSpace(c.Query("offset")); oStr != "" {
		if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
			offset = o
		}
	} else if pStr := strings.TrimSpace(c.Query("page")); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil && p >= 0 {
			offset = p * limit
		}
	}

	var search *string
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		search = &s
	} else if s := strings.TrimSpace(c.Query("search")); s != "" {
		search = &s
	}

	sortBy := strings.TrimSpace(c.Query("sortBy"))
	if sortBy == "" {
		sortBy = strings.TrimSpace(c.Query("sort_by"))
	}
	if sortBy == "" {
		sortBy = strings.TrimSpace(c.Query("sortField"))
	}

	sortDir := strings.TrimSpace(c.Query("sortDir"))
	if sortDir == "" {
		sortDir = strings.TrimSpace(c.Query("sort_dir"))
	}
	if sortDir == "" {
		sortDir = strings.TrimSpace(c.Query("sortDirection"))
	}

	result, err := h.svc.List(c.Request.Context(), domainstudfarm.ListParams{
		Cursor:  cursor,
		Limit:   limit,
		Offset:  offset,
		Search:  search,
		SortBy:  sortBy,
		SortDir: sortDir,
	})
	if err != nil {
		h.respondError(c, h.logger, err)
		return
	}

	items := make([]generated.StudFarmItem, len(result.Items))
	for i, item := range result.Items {
		items[i] = generated.StudFarmItem{
			Id:                  openapi_types.UUID(item.ID),
			FirstName:           item.FirstName,
			LastName:            item.LastName,
			Email:               item.Email,
			Phone:               item.Phone,
			Location:            item.Location,
			CreatedAt:           item.CreatedAt,
			UpdatedAt:           item.UpdatedAt,
			LatestInterviewDate: item.LatestInterviewDate,
			InterviewerName:     item.InterviewerName,
			InterviewNotesUrl:   item.InterviewNotesURL,
			InterviewCount:      &item.InterviewCount,
		}
	}

	c.JSON(http.StatusOK, generated.StudFarmListResponse{
		Items:      items,
		NextCursor: result.NextCursor,
		HasMore:    result.HasMore,
		TotalCount: result.TotalCount,
	})
}

// CreateStudFarm implements generated.ServerInterface.
func (h *Handler) CreateStudFarm(c *gin.Context) {
	if !h.requireAdminOrCallCenterBO(c) {
		return
	}

	var req generated.StudFarmCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondError(c, h.logger, apperr.Validation("Geçersiz istek gövdesi."))
		return
	}

	var lastName string
	if req.LastName != nil {
		lastName = strings.TrimSpace(*req.LastName)
	}
	var email string
	if req.Email != nil {
		email = strings.TrimSpace(*req.Email)
	}

	param := domainstudfarm.CreateParam{
		FirstName: strings.TrimSpace(req.FirstName),
		LastName:  lastName,
		Email:     email,
		Phone:     req.Phone,
		Location:  req.Location,
	}

	sf, err := h.svc.Create(c.Request.Context(), param)
	if err != nil {
		h.respondError(c, h.logger, err)
		return
	}

	item := generated.StudFarmItem{
		Id:        openapi_types.UUID(sf.ID),
		FirstName: sf.FirstName,
		LastName:  sf.LastName,
		Email:     sf.Email,
		Phone:     sf.Phone,
		Location:  sf.Location,
		CreatedAt: sf.CreatedAt,
		UpdatedAt: sf.UpdatedAt,
	}

	c.JSON(http.StatusCreated, item)
}

// DeleteStudFarm implements generated.ServerInterface.
func (h *Handler) DeleteStudFarm(c *gin.Context, studFarmId openapi_types.UUID) {
	if !h.requireAdminOrCallCenterBO(c) {
		return
	}

	err := h.svc.Delete(c.Request.Context(), uuid.UUID(studFarmId))
	if err != nil {
		h.respondError(c, h.logger, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// AddStudFarmNote implements generated.ServerInterface.
func (h *Handler) AddStudFarmNote(c *gin.Context, studFarmId openapi_types.UUID) {
	if !h.requireAdminOrCallCenterBO(c) {
		return
	}

	var req generated.StudFarmNoteCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondError(c, h.logger, apperr.Validation("Geçersiz istek gövdesi."))
		return
	}

	param := domainstudfarm.NoteCreateParam{
		StudFarmID:      uuid.UUID(studFarmId),
		InterviewerName: req.InterviewerName,
		InterviewDate:   req.InterviewDate,
		Notes:           req.Notes,
	}

	if err := h.svc.AddNote(c.Request.Context(), param); err != nil {
		h.respondError(c, h.logger, err)
		return
	}

	c.Status(http.StatusCreated)
}

// ListStudFarmNotes implements generated.ServerInterface.
func (h *Handler) ListStudFarmNotes(c *gin.Context, studFarmId openapi_types.UUID) {
	if !h.requireAdminOrCallCenterBO(c) {
		return
	}

	notes, err := h.svc.ListNotes(c.Request.Context(), uuid.UUID(studFarmId))
	if err != nil {
		h.respondError(c, h.logger, err)
		return
	}

	res := generated.StudFarmNoteListResponse{
		Items: make([]generated.StudFarmNoteResponse, len(notes)),
	}
	for i, n := range notes {
		res.Items[i] = generated.StudFarmNoteResponse{
			Id:              openapi_types.UUID(n.ID),
			InterviewDate:   n.InterviewDate,
			InterviewerName: n.InterviewerName,
			Notes:           n.Notes,
			CreatedAt:       n.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, res)
}

// DeleteStudFarmNote implements generated.ServerInterface.
func (h *Handler) DeleteStudFarmNote(c *gin.Context, studFarmId openapi_types.UUID, noteId openapi_types.UUID) {
	if !h.requireAdminOrCallCenterBO(c) {
		return
	}

	err := h.svc.DeleteNote(c.Request.Context(), uuid.UUID(studFarmId), uuid.UUID(noteId))
	if err != nil {
		h.respondError(c, h.logger, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) UpdateStudFarmNote(c *gin.Context, studFarmId openapi_types.UUID, noteId openapi_types.UUID) {
	if !h.requireAdminOrCallCenterBO(c) {
		return
	}

	ctx := c.Request.Context()
	var req generated.StudFarmNoteCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondError(c, h.logger, apperr.Validation("Geçersiz istek gövdesi."))
		return
	}

	param := domainstudfarm.NoteCreateParam{
		InterviewDate:   req.InterviewDate,
		InterviewerName: req.InterviewerName,
		Notes:           req.Notes,
	}

	err := h.svc.UpdateNote(ctx, uuid.UUID(studFarmId), uuid.UUID(noteId), param)
	if err != nil {
		h.respondError(c, h.logger, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) UpdateStudFarm(c *gin.Context, id openapi_types.UUID) {
	if !h.requireAdminOrCallCenterBO(c) {
		return
	}

	var req generated.StudFarmCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.respondError(c, h.logger, apperr.Validation("Geçersiz istek gövdesi."))
		return
	}

	var lastName string
	if req.LastName != nil {
		lastName = strings.TrimSpace(*req.LastName)
	}
	var email string
	if req.Email != nil {
		email = strings.TrimSpace(*req.Email)
	}

	param := domainstudfarm.CreateParam{
		FirstName: strings.TrimSpace(req.FirstName),
		LastName:  lastName,
		Email:     email,
		Phone:     req.Phone,
		Location:  req.Location,
	}

	err := h.svc.Update(c.Request.Context(), uuid.UUID(id), param)
	if err != nil {
		h.respondError(c, h.logger, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) requireAdminOrCallCenterBO(c *gin.Context) bool {
	principal, ok := authctx.PrincipalFromContext(c.Request.Context())
	if !ok {
		h.respondError(c, h.logger, apperr.Unauthenticated(apperr.CodeUnauthenticated, "Kimlik doğrulama gerekli."))
		return false
	}
	if err := authz.RequireAdminOrCallCenterBO(principal); err != nil {
		h.respondError(c, h.logger, err)
		return false
	}
	return true
}
