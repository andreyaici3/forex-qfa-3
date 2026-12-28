package audit

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	recorder *Recorder
}

func NewHandler(recorder *Recorder) *Handler {
	return &Handler{recorder: recorder}
}

// List godoc
// @Summary List audit logs (admin)
// @Tags Audit Logs
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit (default 100, max 500)"
// @Param actor_type query string false "admin|member|system"
// @Param action query string false "Action contains"
// @Param entity_type query string false "Entity type contains"
// @Success 200 {object} response.Envelope
// @Router /api/v1/admin/audit-logs [get]
func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	logs, err := h.recorder.Query(c.Request.Context(), Filter{
		ActorType:  strings.TrimSpace(c.Query("actor_type")),
		Action:     strings.TrimSpace(c.Query("action")),
		EntityType: strings.TrimSpace(c.Query("entity_type")),
		Limit:      limit,
	})
	if err != nil {
		logging.FromContext(c.Request.Context()).Error("list audit logs failed", "error", err)
		response.InternalServerError(c, "gagal memuat audit log")
		return
	}
	response.Success(c, http.StatusOK, "audit logs retrieved successfully", gin.H{"logs": logs})
}
