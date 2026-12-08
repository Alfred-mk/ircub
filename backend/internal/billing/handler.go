package billing

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(
	service *Service,
	logger *slog.Logger,
) *Handler {

	return &Handler{
		service: service,
		logger:  logger,
	}
}

type PreviewRequest struct {
	TariffClass     TariffClass         `json:"tariff_class" binding:"required"`
	BillingMonth    string              `json:"billing_month" binding:"required"`
	PreviousReading *decimal.Decimal    `json:"previous_reading" binding:"required"`
	CurrentReading  *decimal.Decimal    `json:"current_reading"`
	ReadingType     ReadingType         `json:"reading_type" binding:"required"`
	MeterDigits     int                 `json:"meter_digits" binding:"required,min=1,max=12"`
	IsRollover      bool                `json:"is_rollover"`
	History         []HistoricalReading `json:"history" binding:"max=100"`
}

func (h *Handler) RegisterRoutes(
	router *gin.RouterGroup,
) {
	group := router.Group("/billing")

	group.POST("/preview", h.Preview)
}

func (h *Handler) Preview(c *gin.Context) {

	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		64<<10,
	)

	var request PreviewRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "INVALID_REQUEST",
			"message": "Invalid billing request",
		})
		return
	}

	billingMonth, err := time.Parse(
		"2006-01",
		request.BillingMonth,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "INVALID_BILLING_MONTH",
			"message": "Billing month must use YYYY-MM format",
		})
		return
	}

	bill, err := h.service.PreviewBill(
		c.Request.Context(),
		request.TariffClass,
		billingMonth,
		CalculationInput{
			PreviousReading: *request.PreviousReading,
			CurrentReading:  request.CurrentReading,
			ReadingType:     request.ReadingType,
			MeterDigits:     request.MeterDigits,
			IsRollover:      request.IsRollover,
			History:         request.History,
		},
	)

	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bill calculated successfully",
		"data":    bill,
	})
}

func (h *Handler) handleError(
	c *gin.Context,
	err error,
) {

	switch {

	case errors.Is(err, ErrTariffNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "TARIFF_NOT_FOUND",
			"message": "No effective tariff plan found",
		})

	case errors.Is(err, ErrInvalidReading),
		errors.Is(err, ErrUnexpectedRollover),
		errors.Is(err, ErrInsufficientHistory):

		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":   "BILLING_VALIDATION_ERROR",
			"message": err.Error(),
		})

	default:
		h.logger.Error(
			"billing calculation failed",
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "INTERNAL_ERROR",
			"message": "Unable to calculate bill",
		})
	}
}
