package repository

import (
	"context"
	"time"

	"subscriptions-service/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepository(db *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	var endDate *time.Time
	if s.EndDate != nil {
		endDate = &s.EndDate.Time
	}

	var start time.Time
	var end *time.Time
	err := r.db.QueryRow(ctx, query, s.ID, s.ServiceName, s.Price, s.UserID, s.StartDate.Time, endDate).
		Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &start, &end, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return model.Subscription{}, err
	}
	s.StartDate = model.MonthDate{Time: start}
	if end != nil {
		s.EndDate = &model.MonthDate{Time: *end}
	}
	return s, nil
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at FROM subscriptions WHERE id=$1`
	return scanSubscription(r.db.QueryRow(ctx, query, id))
}

func (r *SubscriptionRepository) List(ctx context.Context) ([]model.Subscription, error) {
	rows, err := r.db.Query(ctx, `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at FROM subscriptions ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Subscription, 0)
	for rows.Next() {
		item, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SubscriptionRepository) Update(ctx context.Context, id uuid.UUID, s model.Subscription) (model.Subscription, error) {
	query := `
		UPDATE subscriptions
		SET service_name=$2, price=$3, user_id=$4, start_date=$5, end_date=$6, updated_at=NOW()
		WHERE id=$1
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	var endDate *time.Time
	if s.EndDate != nil {
		endDate = &s.EndDate.Time
	}
	return scanSubscription(r.db.QueryRow(ctx, query, id, s.ServiceName, s.Price, s.UserID, s.StartDate.Time, endDate))
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
	return err
}

func (r *SubscriptionRepository) Total(ctx context.Context, from, to time.Time, userID *uuid.UUID, serviceName *string) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE start_date <= $2
		  AND (end_date IS NULL OR end_date >= $1)
		  AND ($3::uuid IS NULL OR user_id = $3)
		  AND ($4::text IS NULL OR service_name = $4)`

	var total int
	err := r.db.QueryRow(ctx, query, from, to, userID, serviceName).Scan(&total)
	return total, err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanSubscription(row scanner) (model.Subscription, error) {
	var s model.Subscription
	var start time.Time
	var end *time.Time

	err := row.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &start, &end, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return model.Subscription{}, err
		}
		return model.Subscription{}, err
	}

	s.StartDate = model.MonthDate{Time: start}
	if end != nil {
		s.EndDate = &model.MonthDate{Time: *end}
	}
	return s, nil
}
