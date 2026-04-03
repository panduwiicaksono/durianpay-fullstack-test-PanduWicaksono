package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
)

type ListFilter struct {
	Status *string
	ID     *string
	Sort   *string
}

type PaymentRepository interface {
	ListPayments(filter ListFilter) ([]entity.Payment, error)
}

type Payment struct {
	db *sql.DB
}

func NewPaymentRepo(db *sql.DB) *Payment {
	return &Payment{db: db}
}

func (r *Payment) ListPayments(filter ListFilter) ([]entity.Payment, error) {
	query := `SELECT id, merchant, status, amount, created_at FROM payments`
	var args []any
	var clauses []string

	if filter.Status != nil && *filter.Status != "" {
		clauses = append(clauses, "status = ?")
		args = append(args, *filter.Status)
	}
	if filter.ID != nil && *filter.ID != "" {
		clauses = append(clauses, "id = ?")
		args = append(args, *filter.ID)
	}
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " " + buildSortClause(filter.Sort)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, entity.WrapError(err, entity.ErrorCodeInternal, "db error")
	}
	defer rows.Close()

	payments := make([]entity.Payment, 0)
	for rows.Next() {
		var p entity.Payment
		if err := rows.Scan(&p.ID, &p.Merchant, &p.Status, &p.Amount, &p.CreatedAt); err != nil {
			return nil, entity.WrapError(err, entity.ErrorCodeInternal, "db error")
		}
		payments = append(payments, p)
	}
	if err := rows.Err(); err != nil {
		return nil, entity.WrapError(err, entity.ErrorCodeInternal, "db error")
	}

	return payments, nil
}

func buildSortClause(sort *string) string {
	if sort == nil || *sort == "" {
		return "ORDER BY created_at DESC"
	}

	field := strings.TrimSpace(*sort)
	order := "ASC"
	if strings.HasPrefix(field, "-") {
		order = "DESC"
		field = strings.TrimPrefix(field, "-")
	}

	switch field {
	case "created_at", "amount", "merchant", "status", "id":
		return fmt.Sprintf("ORDER BY %s %s", field, order)
	default:
		return "ORDER BY created_at DESC"
	}
}
