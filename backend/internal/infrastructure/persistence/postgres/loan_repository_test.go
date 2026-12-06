package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/diogenes-moreira/creditos/backend/internal/domain/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pg "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestLoanRepositoryFindAllOnPostgres runs against a real, disposable
// Postgres: set PRESTIA_TEST_DATABASE_DSN (e.g. a docker postgres:16). It
// drops and recreates the tables it uses.
func TestLoanRepositoryFindAllOnPostgres(t *testing.T) {
	dsn := os.Getenv("PRESTIA_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set PRESTIA_TEST_DATABASE_DSN to a disposable Postgres to run")
	}
	db, err := gorm.Open(pg.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
	require.NoError(t, err)
	ctx := context.Background()
	m := db.Migrator()
	for _, table := range []any{&model.Installment{}, &model.Loan{}, &model.CreditLine{}, &model.Client{}, &model.User{}} {
		require.NoError(t, m.DropTable(table))
	}
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.Client{}, &model.CreditLine{}, &model.Loan{}, &model.Installment{}))

	now := time.Now()
	user := model.User{ID: uuid.New(), FirebaseUID: "uid-1", Email: "ana@example.com", Role: "client", IsActive: true, CreatedAt: now, UpdatedAt: now}
	require.NoError(t, db.Create(&user).Error)
	client := model.Client{ID: uuid.New(), UserID: user.ID, FirstName: "Ana", LastName: "Ganadera", DNI: "1000000103", CUIT: "1000000103", DateOfBirth: now.AddDate(-40, 0, 0), CreatedAt: now, UpdatedAt: now}
	require.NoError(t, db.Omit("User").Create(&client).Error)
	line := model.CreditLine{ID: uuid.New(), ClientID: client.ID, MaxAmount: decimal.NewFromInt(1000), InterestRate: decimal.NewFromInt(24), MaxInstallments: 3, Status: model.CreditLineApproved, CreatedAt: now, UpdatedAt: now}
	require.NoError(t, db.Omit("Client").Create(&line).Error)

	newLoan := func(status model.LoanStatus, age time.Duration) model.Loan {
		id := uuid.New()
		loan := model.Loan{
			ID: id, ClientID: client.ID, CreditLineID: line.ID, Principal: decimal.NewFromInt(100), InterestRate: decimal.NewFromInt(24),
			NumInstallments: 1, AmortizationType: model.AmortizationInterestIncluded, Status: status,
			CreatedAt: now.Add(-age), UpdatedAt: now,
			Installments: []model.Installment{{ID: uuid.New(), LoanID: id, Number: 1, DueDate: now.AddDate(0, 1, 0),
				CapitalAmount: decimal.NewFromInt(100), InterestAmount: decimal.Zero, IVAAmount: decimal.Zero, TotalAmount: decimal.NewFromInt(100),
				PaidAmount: decimal.Zero, PaidCapital: decimal.Zero, PaidInterest: decimal.Zero, RemainingAmount: decimal.NewFromInt(100),
				Status: model.InstallmentPending}},
		}
		require.NoError(t, db.Omit("Client", "CreditLine").Create(&loan).Error)
		return loan
	}
	oldActive := newLoan(model.LoanActive, 3*time.Hour)
	pending := newLoan(model.LoanPending, 2*time.Hour)
	newActive := newLoan(model.LoanActive, time.Hour)

	repo := NewLoanRepository(db)

	all, total, err := repo.FindAll(ctx, nil, 0, 20)
	require.NoError(t, err)
	assert.EqualValues(t, 3, total)
	require.Len(t, all, 3)
	assert.Equal(t, []uuid.UUID{newActive.ID, pending.ID, oldActive.ID}, []uuid.UUID{all[0].ID, all[1].ID, all[2].ID}, "newest first")
	assert.Equal(t, "Ana", all[0].Client.FirstName, "with its client")
	assert.Len(t, all[0].Installments, 1, "with its installments")

	active, total, err := repo.FindAll(ctx, []model.LoanStatus{model.LoanActive}, 0, 20)
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)
	assert.Len(t, active, 2)

	some, total, err := repo.FindAll(ctx, []model.LoanStatus{model.LoanPending, model.LoanCompleted}, 0, 20)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	require.Len(t, some, 1)
	assert.Equal(t, pending.ID, some[0].ID)

	page, total, err := repo.FindAll(ctx, nil, 1, 1)
	require.NoError(t, err)
	assert.EqualValues(t, 3, total, "the total counts every match, not the page")
	require.Len(t, page, 1)
	assert.Equal(t, pending.ID, page[0].ID)
}
