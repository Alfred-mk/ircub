package capture

import (
	"net/http"
	"strings"

	"github.com/Alfred-mk/ircub/backend/assessment/concurrency"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB        *pgxpool.Pool
	Processor *concurrency.Processor
}

func (h *Handler) Register(r *gin.RouterGroup) {
	r.GET("/capture/payers", h.SearchPayers)
	r.GET("/capture/payers/:id/assessments", h.Assessments)
	r.POST("/capture/payments", h.Submit)
}

func (h *Handler) SearchPayers(c *gin.Context) {

	search := strings.TrimSpace(c.Query("search"))

	if search == "" || len(search) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Enter a valid search value",
		})
		return
	}

	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT DISTINCT
			p.payer_id::TEXT,
			p.full_name,
			p.tin,
			COALESCE(p.phone, '')
		FROM payer p
		LEFT JOIN water_account wa
			ON wa.payer_id = p.payer_id
		WHERE p.is_active = TRUE
		  AND (
			p.tin = $1
			OR p.phone = $1
			OR wa.account_no = $1
		  )
		ORDER BY p.full_name
		LIMIT 20
	`, search)

	if err != nil {
		c.JSON(500, gin.H{"error": "Search failed"})
		return
	}

	defer rows.Close()

	results := make([]gin.H, 0)

	for rows.Next() {
		var id, name, tin, phone string

		if err := rows.Scan(
			&id, &name, &tin, &phone,
		); err != nil {
			c.JSON(500, gin.H{"error": "Search failed"})
			return
		}

		results = append(results, gin.H{
			"payer_id":  id,
			"full_name": name,
			"tin":       tin,
			"phone":     phone,
		})
	}

	if rows.Err() != nil {
		c.JSON(500, gin.H{"error": "Search failed"})
		return
	}

	c.JSON(200, results)
}

func (h *Handler) Assessments(c *gin.Context) {

	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT
			a.assessment_id::TEXT,
			a.revenue_code,
			rt.name,
			a.control_number,
			a.currency,
			GREATEST(
				a.amount_due + a.penalty_amount -
				COALESCE((
					SELECT SUM(p.base_amount)
					FROM payment p
					WHERE p.assessment_id = a.assessment_id
					  AND p.status = 'SUCCESS'
					  AND p.base_currency = a.currency
				), 0),
				0
			)::TEXT
		FROM assessment a
		JOIN revenue_type rt
			ON rt.revenue_code = a.revenue_code
		WHERE a.payer_id::TEXT = $1
		  AND a.status IN ('OPEN', 'PART_PAID')
		  AND rt.is_active = TRUE
		ORDER BY a.due_date
	`, c.Param("id"))

	if err != nil {
		c.JSON(500, gin.H{
			"error": "Could not retrieve assessments",
		})
		return
	}

	defer rows.Close()

	results := make([]gin.H, 0)

	for rows.Next() {

		var id, code, name, control, currency, balance string

		if err := rows.Scan(
			&id, &code, &name,
			&control, &currency, &balance,
		); err != nil {
			c.JSON(500, gin.H{"error": "Query failed"})
			return
		}

		results = append(results, gin.H{
			"assessment_id":  id,
			"revenue_code":   code,
			"revenue_name":   name,
			"control_number": control,
			"currency":       currency,
			"outstanding":    balance,
		})
	}

	if rows.Err() != nil {
		c.JSON(500, gin.H{"error": "Query failed"})
		return
	}

	c.JSON(200, results)
}

func (h *Handler) Submit(c *gin.Context) {

	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		1<<20,
	)

	var payments []concurrency.Payment

	if err := c.ShouldBindJSON(&payments); err != nil {
		c.JSON(400, gin.H{"error": "Invalid payment data"})
		return
	}

	if len(payments) == 0 || len(payments) > 50 {
		c.JSON(400, gin.H{
			"error": "Provide between 1 and 50 payment lines",
		})
		return
	}

	results, err := h.Processor.ProcessBatch(
		c.Request.Context(),
		payments,
		5,
	)

	accepted, rejected, failed := 0, 0, 0

	for _, result := range results {
		switch result.Status {
		case "ACCEPTED":
			accepted++
		case "REJECTED":
			rejected++
		default:
			failed++
		}
	}

	status := http.StatusOK

	if err != nil || failed > 0 {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"received": len(payments),
		"accepted": accepted,
		"rejected": rejected,
		"failed":   failed,
		"results":  results,
	})
}
