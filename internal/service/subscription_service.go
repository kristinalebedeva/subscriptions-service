package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"subscriptions-service/internal/model"
	"subscriptions-service/internal/repository"

	"github.com/google/uuid"
)

var ErrBadRequest = errors.New("bad request")

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(repo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, req model.CreateSubscriptionRequest) (model.Subscription, error) {
	if strings.TrimSpace(req.ServiceName) == "" || req.Price < 0 || req.UserID == uuid.Nil || req.StartDate.Time.IsZero() {
		return model.Subscription{}, ErrBadRequest
	}
	item := model.Subscription{
		ID:          uuid.New(),
		ServiceName: strings.TrimSpace(req.ServiceName),
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}
	return s.repo.Create(ctx, item)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context) ([]model.Subscription, error) {
	return s.repo.List(ctx)
}

func (s *SubscriptionService) Update(ctx context.Context, id uuid.UUID, req model.UpdateSubscriptionRequest) (model.Subscription, error) {
	if strings.TrimSpace(req.ServiceName) == "" || req.Price < 0 || req.UserID == uuid.Nil || req.StartDate.Time.IsZero() {
		return model.Subscription{}, ErrBadRequest
	}
	item := model.Subscription{
		ServiceName: strings.TrimSpace(req.ServiceName),
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}
	return s.repo.Update(ctx, id, item)
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) Total(ctx context.Context, from, to time.Time, userID *uuid.UUID, serviceName *string) (int, error) {
	if from.IsZero() || to.IsZero() || from.After(to) {
		return 0, ErrBadRequest
	}
	if serviceName != nil {
		v := strings.TrimSpace(*serviceName)
		serviceName = &v
	}
	return s.repo.Total(ctx, from, to, userID, serviceName)
}
