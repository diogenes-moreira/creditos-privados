package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/diogenes-moreira/creditos/backend/internal/application/service"
	"github.com/diogenes-moreira/creditos/backend/internal/domain/model"
	"github.com/diogenes-moreira/creditos/backend/internal/domain/port"
	"github.com/diogenes-moreira/creditos/backend/internal/infrastructure/http/gin/handler"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// listedLoans is a loan repository that only lists, and keeps the filter and
// page it was asked for.
type listedLoans struct {
	port.LoanRepository
	loans         []model.Loan
	statuses      []model.LoanStatus
	offset, limit int
}

func (r *listedLoans) FindAll(_ context.Context, statuses []model.LoanStatus, offset, limit int) ([]model.Loan, int64, error) {
	r.statuses, r.offset, r.limit = statuses, offset, limit
	var out []model.Loan
	for _, l := range r.loans {
		if len(statuses) == 0 || slices.Contains(statuses, l.Status) {
			out = append(out, l)
		}
	}
	return out, int64(len(out)), nil
}

func loanListRouter(repo *listedLoans) *gin.Engine {
	gin.SetMode(gin.TestMode)
	credit := service.NewCreditService(nil, repo, nil, nil, nil, nil, nil, nil)
	h := handler.NewLoanHandler(credit, nil, nil, 0, nil)
	r := gin.New()
	r.GET("/admin/loans", h.ListLoans)
	return r
}

type loanListBody struct {
	Data []struct {
		ID             string `json:"id"`
		Status         string `json:"status"`
		ClientName     string `json:"clientName"`
		PartnerManaged bool   `json:"partnerManaged"`
	} `json:"data"`
	Total  int64 `json:"total"`
	Offset int   `json:"offset"`
	Limit  int   `json:"limit"`
}

func getLoans(t *testing.T, r *gin.Engine, query string) (*httptest.ResponseRecorder, loanListBody) {
	t.Helper()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin/loans"+query, nil))
	var body loanListBody
	if w.Code == http.StatusOK {
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	}
	return w, body
}

func TestListLoans(t *testing.T) {
	client := model.Client{ID: uuid.New(), FirstName: "Ana", LastName: "Ganadera"}
	active := model.Loan{ID: uuid.New(), ClientID: client.ID, Client: client, Status: model.LoanActive, ExternalReference: "odoo-invoice:7"}
	pending := model.Loan{ID: uuid.New(), ClientID: client.ID, Client: client, Status: model.LoanPending}
	repo := &listedLoans{loans: []model.Loan{active, pending}}
	r := loanListRouter(repo)

	t.Run("without a status it lists every loan, with its client", func(t *testing.T) {
		w, body := getLoans(t, r, "")
		require.Equal(t, http.StatusOK, w.Code)
		assert.Empty(t, repo.statuses)
		assert.EqualValues(t, 2, body.Total)
		require.Len(t, body.Data, 2)
		assert.Equal(t, "Ana Ganadera", body.Data[0].ClientName)
		assert.Equal(t, 0, body.Offset)
		assert.Equal(t, 20, body.Limit)
	})

	t.Run("the active loans, which the pending list leaves out", func(t *testing.T) {
		w, body := getLoans(t, r, "?status=active")
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, []model.LoanStatus{model.LoanActive}, repo.statuses)
		require.Len(t, body.Data, 1)
		assert.Equal(t, active.ID.String(), body.Data[0].ID)
		assert.Equal(t, "active", body.Data[0].Status)
		assert.True(t, body.Data[0].PartnerManaged, "an Odoo invoice's loan is marked")
	})

	t.Run("several statuses", func(t *testing.T) {
		w, body := getLoans(t, r, "?status=pending,approved")
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, []model.LoanStatus{model.LoanPending, model.LoanApproved}, repo.statuses)
		assert.EqualValues(t, 1, body.Total)
	})

	t.Run("an unknown status is a bad request", func(t *testing.T) {
		w, _ := getLoans(t, r, "?status=disbursed")
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "disbursed")
	})

	t.Run("the page is bounded", func(t *testing.T) {
		w, body := getLoans(t, r, "?limit=500&offset=-3")
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, 100, repo.limit)
		assert.Equal(t, 0, repo.offset)
		assert.Equal(t, 100, body.Limit)
		assert.Equal(t, 0, body.Offset)
	})
}
