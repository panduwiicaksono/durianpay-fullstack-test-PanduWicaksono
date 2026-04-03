package usecase

import (
	"testing"
	"time"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
)

type mockPaymentRepo struct {
	filter   repository.ListFilter
	payments []entity.Payment
	err      error
}

func (m *mockPaymentRepo) ListPayments(filter repository.ListFilter) ([]entity.Payment, error) {
	m.filter = filter
	if m.err != nil {
		return nil, m.err
	}
	return m.payments, nil
}

func TestListPaymentsNormalizesStatus(t *testing.T) {
	repo := &mockPaymentRepo{
		payments: []entity.Payment{
			{ID: "1", Status: "completed", Merchant: "Shop", Amount: "1000", CreatedAt: time.Now()},
		},
	}

	uc := NewPaymentUsecase(repo)
	status := " Completed "

	result, err := uc.ListPayments(&status, nil, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 payment, got %d", len(result))
	}
	if repo.filter.Status == nil || *repo.filter.Status != "completed" {
		t.Fatalf("expected normalized status completed, got %+v", repo.filter.Status)
	}
}

func TestListPaymentsRejectsInvalidStatus(t *testing.T) {
	repo := &mockPaymentRepo{}
	uc := NewPaymentUsecase(repo)
	status := "settled"

	_, err := uc.ListPayments(&status, nil, nil)
	if err == nil {
		t.Fatal("expected invalid status error")
	}
}
