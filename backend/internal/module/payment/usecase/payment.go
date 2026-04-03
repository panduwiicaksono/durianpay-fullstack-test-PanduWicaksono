package usecase

import (
	"strings"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
)

type PaymentUsecase interface {
	ListPayments(status, id, sort *string) ([]entity.Payment, error)
}

type Payment struct {
	repo repository.PaymentRepository
}

func NewPaymentUsecase(repo repository.PaymentRepository) *Payment {
	return &Payment{repo: repo}
}

func (u *Payment) ListPayments(status, id, sort *string) ([]entity.Payment, error) {
	if status != nil && *status != "" {
		normalized := strings.TrimSpace(strings.ToLower(*status))
		switch normalized {
		case "completed", "processing", "failed":
			status = &normalized
		default:
			return nil, entity.ErrorBadRequest("invalid status filter")
		}
	}

	return u.repo.ListPayments(repository.ListFilter{
		Status: status,
		ID:     id,
		Sort:   sort,
	})
}
