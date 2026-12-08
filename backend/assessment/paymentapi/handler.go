package paymentapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Alfred-mk/ircub/backend/assessment/concurrency"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	Processor *concurrency.Processor
	Secrets   map[string]string
}

type Summary struct {
	Received int                  `json:"received"`
	Accepted int                  `json:"accepted"`
	Rejected int                  `json:"rejected"`
	Failed   int                  `json:"failed"`
	Results  []concurrency.Result `json:"results"`
}

func (h *Handler) Register(r *gin.RouterGroup) {
	r.POST("/payments/callback/:provider", h.Callback)
	r.POST("/payments/bulk", h.Bulk)
}

func (h *Handler) Callback(c *gin.Context) {

	provider := strings.ToUpper(c.Param("provider"))

	body, ok := h.authenticate(c, provider)
	if !ok {
		return
	}

	var payment concurrency.Payment

	if err := json.Unmarshal(body, &payment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid payment notification",
		})
		return
	}

	expectedChannel := map[string]string{
		"BANK":         "BANK",
		"MOBILE_MONEY": "MOBILE_MONEY",
	}[provider]

	if expectedChannel == "" ||
		payment.Channel != expectedChannel {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Payment channel does not match provider",
		})
		return
	}

	h.process(c, []concurrency.Payment{payment})
}

func (h *Handler) Bulk(c *gin.Context) {

	body, ok := h.authenticate(c, "BULK")
	if !ok {
		return
	}

	var payments []concurrency.Payment

	if err := json.Unmarshal(body, &payments); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Expected a JSON array of payments",
		})
		return
	}

	if len(payments) == 0 || len(payments) > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Batch must contain 1 to 1000 payments",
		})
		return
	}

	h.process(c, payments)
}

func (h *Handler) authenticate(
	c *gin.Context,
	provider string,
) ([]byte, bool) {

	secret, exists := h.Secrets[provider]

	if !exists || secret == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unknown payment provider",
		})
		return nil, false
	}

	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		2<<20, // 2 MB
	)

	body, err := io.ReadAll(c.Request.Body)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid or oversized request body",
		})
		return nil, false
	}

	valid := VerifySignature(
		body,
		c.GetHeader("X-Timestamp"),
		c.GetHeader("X-Signature"),
		secret,
		time.Now(),
	)

	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid or expired signature",
		})
		return nil, false
	}

	return body, true
}

func (h *Handler) process(
	c *gin.Context,
	payments []concurrency.Payment,
) {

	results, err := h.Processor.ProcessBatch(
		c.Request.Context(),
		payments,
		5,
	)

	summary := Summary{
		Received: len(payments),
		Results:  results,
	}

	for _, result := range results {

		switch result.Status {
		case "ACCEPTED":
			summary.Accepted++

		case "REJECTED":
			summary.Rejected++

		case "FAILED":
			summary.Failed++
		}
	}

	if err != nil || summary.Failed > 0 {
		c.JSON(http.StatusServiceUnavailable, summary)
		return
	}

	c.JSON(http.StatusOK, summary)
}
