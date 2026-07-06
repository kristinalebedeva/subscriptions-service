package model

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

const monthLayout = "01-2006"

type MonthDate struct {
	time.Time
}

func (d *MonthDate) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if strings.TrimSpace(s) == "" {
		return nil
	}
	t, err := time.Parse(monthLayout, s)
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}

func (d MonthDate) MarshalJSON() ([]byte, error) {
	if d.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.Time.Format(monthLayout))
}

type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   MonthDate  `json:"start_date"`
	EndDate     *MonthDate `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateSubscriptionRequest struct {
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   MonthDate  `json:"start_date"`
	EndDate     *MonthDate `json:"end_date,omitempty"`
}

type UpdateSubscriptionRequest struct {
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   MonthDate  `json:"start_date"`
	EndDate     *MonthDate `json:"end_date,omitempty"`
}

type TotalResponse struct {
	Total int `json:"total"`
}
