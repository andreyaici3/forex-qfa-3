package billing

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	authMiddleware "github.com/andreyaici3/forex-qfa-3/internal/auth/middleware"
	"github.com/andreyaici3/forex-qfa-3/internal/http/response"
	"github.com/andreyaici3/forex-qfa-3/internal/logging"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const maxProofBytes = 5 << 20

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{service: service, logger: logger}
}

func currentUserID(c *gin.Context) (uuid.UUID, bool) {
	identity, ok := authMiddleware.GetUserIdentity(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return uuid.Nil, false
	}
	return identity.UserID, true
}

func parsePaymentID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "id pembayaran tidak valid")
		return uuid.Nil, false
	}
	return id, true
}

func validateProofBytes(data []byte) (string, error) {
	if len(data) > maxProofBytes {
		return "", errors.New("ukuran bukti melebihi 5MB")
	}
	mime := strings.Split(http.DetectContentType(data), ";")[0]
	switch mime {
	case "image/png", "image/jpeg", "image/webp", "application/pdf":
		return mime, nil
	default:
		return "", errors.New("bukti harus gambar png/jpeg/webp atau pdf")
	}
}

// Create godoc
// @Summary Create a license payment request
// @Description Member mengirim permintaan perpanjangan lisensi akun MT5 dengan bukti bayar opsional. Tidak ada invite channel.
// @Tags Billing
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param mt5_account_id formData string true "MT5 account ID"
// @Param months formData int true "Duration in months"
// @Param amount formData number true "Payment amount"
// @Param proof formData file false "Payment proof (png/jpeg/webp/pdf, max 5MB)"
// @Success 201 {object} response.Envelope{data=map[string]Payment}
// @Router /api/v1/me/payments [post]
func (h *Handler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxProofBytes+2<<20)
	if err := c.Request.ParseMultipartForm(maxProofBytes + 1<<20); err != nil {
		response.BadRequest(c, "form multipart tidak valid")
		return
	}
	accountID, err := uuid.Parse(strings.TrimSpace(c.PostForm("mt5_account_id")))
	if err != nil {
		response.BadRequest(c, "mt5_account_id tidak valid")
		return
	}
	months, err := strconv.Atoi(strings.TrimSpace(c.PostForm("months")))
	if err != nil {
		response.BadRequest(c, "months tidak valid")
		return
	}
	amount, err := strconv.ParseFloat(strings.TrimSpace(c.PostForm("amount")), 64)
	if err != nil {
		response.BadRequest(c, "amount tidak valid")
		return
	}
	var proof []byte
	var proofMime string
	if file, _, ferr := c.Request.FormFile("proof"); ferr == nil {
		defer file.Close()
		proof, err = io.ReadAll(io.LimitReader(file, maxProofBytes+1))
		if err != nil {
			response.BadRequest(c, "gagal membaca bukti bayar")
			return
		}
		proofMime, err = validateProofBytes(proof)
		if err != nil {
			response.BadRequest(c, err.Error())
			return
		}
	}
	payment, err := h.service.CreatePayment(c.Request.Context(), userID, accountID, months, amount, proof, proofMime)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "permintaan pembayaran berhasil dibuat", gin.H{"payment": payment})
}

// ListMine godoc
// @Summary List my payment requests
// @Tags Billing
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Envelope{data=map[string][]Payment}
// @Router /api/v1/me/payments [get]
func (h *Handler) ListMine(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	list, err := h.service.ListPaymentsByUser(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "pembayaran berhasil diambil", gin.H{"payments": list})
}

// AdminList godoc
// @Summary List payment requests (admin)
// @Tags Billing
// @Produce json
// @Security BearerAuth
// @Param status query string false "pending|approved|rejected"
// @Success 200 {object} response.Envelope{data=map[string][]Payment}
// @Router /api/v1/admin/payments [get]
func (h *Handler) AdminList(c *gin.Context) {
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	list, err := h.service.ListPaymentsAdmin(c.Request.Context(), status)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "pembayaran berhasil diambil", gin.H{"payments": list})
}

// AdminGet godoc
// @Summary Get payment request detail (admin)
// @Tags Billing
// @Produce json
// @Security BearerAuth
// @Param id path string true "Payment ID"
// @Success 200 {object} response.Envelope{data=map[string]Payment}
// @Router /api/v1/admin/payments/{id} [get]
func (h *Handler) AdminGet(c *gin.Context) {
	id, ok := parsePaymentID(c)
	if !ok {
		return
	}
	payment, err := h.service.GetPayment(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "pembayaran berhasil diambil", gin.H{"payment": payment})
}

// AdminProof godoc
// @Summary Download payment proof (admin)
// @Tags Billing
// @Produce application/octet-stream
// @Security BearerAuth
// @Param id path string true "Payment ID"
// @Success 200 {string} binary
// @Router /api/v1/admin/payments/{id}/proof [get]
func (h *Handler) AdminProof(c *gin.Context) {
	id, ok := parsePaymentID(c)
	if !ok {
		return
	}
	data, mime, err := h.service.Proof(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.Header("Cache-Control", "private, max-age=60")
	c.Data(http.StatusOK, mime, data)
}

// Approve godoc
// @Summary Approve a payment request
// @Description Approve pembayaran dan perpanjang lisensi akun MT5. Tidak membuat invite channel.
// @Tags Billing
// @Produce json
// @Security BearerAuth
// @Param id path string true "Payment ID"
// @Success 200 {object} response.Envelope{data=map[string]Payment}
// @Router /api/v1/admin/payments/{id}/approve [post]
func (h *Handler) Approve(c *gin.Context) {
	adminID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := parsePaymentID(c)
	if !ok {
		return
	}
	payment, err := h.service.ApprovePayment(c.Request.Context(), id, adminID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "pembayaran disetujui", gin.H{"payment": payment})
}

type RejectRequest struct {
	Reason string `json:"reason"`
}

// Reject godoc
// @Summary Reject a payment request
// @Tags Billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Payment ID"
// @Param request body RejectRequest true "Reject reason"
// @Success 200 {object} response.Envelope{data=map[string]Payment}
// @Router /api/v1/admin/payments/{id}/reject [post]
func (h *Handler) Reject(c *gin.Context) {
	adminID, ok := currentUserID(c)
	if !ok {
		return
	}
	id, ok := parsePaymentID(c)
	if !ok {
		return
	}
	var req RejectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "request body tidak valid")
		return
	}
	payment, err := h.service.RejectPayment(c.Request.Context(), id, adminID, req.Reason)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "pembayaran ditolak", gin.H{"payment": payment})
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, ErrInvalid):
		response.BadRequest(c, err.Error())
	case errors.Is(err, ErrConflict):
		response.Conflict(c, err.Error())
	default:
		logging.FromContext(c.Request.Context()).Error("billing error", "error", err)
		response.InternalServerError(c, "terjadi kesalahan pada billing")
	}
}
