// File: internal/loan/adapters/primary/http/handler.go
package http

import (
	"net/http"

	"github.com/dzaka-eryan/amartha-billing-engine/internal/loan/core/ports"
	"github.com/gin-gonic/gin"
)

type LoanHandler struct {
	service ports.LoanService
}

func NewLoanHandler(service ports.LoanService) *LoanHandler {
	return &LoanHandler{service: service}
}

type CreateLoanRequest struct {
	Principal float64 `json:"principal" binding:"required,gt=0"`
	Weeks     int     `json:"weeks" binding:"required,gt=0"`
}

func (h *LoanHandler) CreateLoan(c *gin.Context) {
	var req CreateLoanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	const annualInterestRate = 0.10
	loan, err := h.service.CreateNewLoan(c.Request.Context(), req.Principal, annualInterestRate, req.Weeks)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memproses permintaan"})
		return
	}
	c.JSON(http.StatusCreated, loan)
}
