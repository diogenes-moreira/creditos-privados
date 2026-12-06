package model_test

import (
	"testing"

	"github.com/diogenes-moreira/creditos/backend/internal/domain/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLoanStatuses(t *testing.T) {
	t.Run("empty means no filter", func(t *testing.T) {
		for _, in := range []string{"", " ", ",,"} {
			got, err := model.ParseLoanStatuses(in)
			require.NoError(t, err)
			assert.Empty(t, got, in)
		}
	})
	t.Run("reads a list, trimmed, lower-cased, without repeats", func(t *testing.T) {
		got, err := model.ParseLoanStatuses(" Active, pending ,active,")
		require.NoError(t, err)
		assert.Equal(t, []model.LoanStatus{model.LoanActive, model.LoanPending}, got)
	})
	t.Run("every status is accepted", func(t *testing.T) {
		for _, s := range model.LoanStatuses {
			got, err := model.ParseLoanStatuses(string(s))
			require.NoError(t, err)
			assert.Equal(t, []model.LoanStatus{s}, got)
		}
	})
	t.Run("an unknown status is an error", func(t *testing.T) {
		_, err := model.ParseLoanStatuses("active,disbursed")
		assert.ErrorContains(t, err, `"disbursed"`)
	})
}
