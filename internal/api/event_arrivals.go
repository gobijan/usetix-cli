package api

import (
	"context"
	"net/url"
)

type ArrivalInterval struct {
	StartsAt      string `json:"starts_at"`
	EndsAt        string `json:"ends_at"`
	RedeemedCount int    `json:"redeemed_count"`
}

type ArrivalSummary struct {
	AdmissionCount int     `json:"admission_count"`
	RedeemedCount  int     `json:"redeemed_count"`
	RemainingCount int     `json:"remaining_count"`
	RedemptionRate float64 `json:"redemption_rate"`
}

type EventArrivals struct {
	Event struct {
		Slug  string `json:"slug"`
		Title string `json:"title"`
	} `json:"event"`
	GeneratedAt     string            `json:"generated_at"`
	Timezone        string            `json:"timezone"`
	Live            bool              `json:"live"`
	IntervalMinutes int               `json:"interval_minutes"`
	Summary         ArrivalSummary    `json:"summary"`
	Peak            *ArrivalInterval  `json:"peak"`
	Intervals       []ArrivalInterval `json:"intervals"`
}

type v1EventArrivalReport struct {
	EventID         string  `json:"event_id"`
	EventSlug       string  `json:"event_slug"`
	EventTitle      string  `json:"event_title"`
	Timezone        string  `json:"timezone"`
	GeneratedAt     string  `json:"generated_at"`
	Live            bool    `json:"live"`
	IntervalMinutes int32   `json:"interval_minutes"`
	RedeemedCount   int64   `json:"redeemed_count"`
	RemainingCount  int64   `json:"remaining_count"`
	TotalCount      int64   `json:"total_count"`
	ArrivalRatePct  float64 `json:"arrival_rate_pct"`
	Peak            *struct {
		StartsAt      string `json:"starts_at"`
		EndsAt        string `json:"ends_at"`
		RedeemedCount int64  `json:"redeemed_count"`
	} `json:"peak"`
	Intervals []struct {
		StartsAt      string `json:"starts_at"`
		EndsAt        string `json:"ends_at"`
		RedeemedCount int64  `json:"redeemed_count"`
	} `json:"intervals"`
}

func (client *Client) GetEventArrivals(ctx context.Context, slug string) (EventArrivals, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return EventArrivals{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return EventArrivals{}, err
	}
	var raw v1EventArrivalReport
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/arrivals"), &raw); err != nil {
		return EventArrivals{}, err
	}

	report := EventArrivals{
		GeneratedAt:     raw.GeneratedAt,
		Timezone:        raw.Timezone,
		Live:            raw.Live,
		IntervalMinutes: int(raw.IntervalMinutes),
		Summary: ArrivalSummary{
			AdmissionCount: int(raw.TotalCount),
			RedeemedCount:  int(raw.RedeemedCount),
			RemainingCount: int(raw.RemainingCount),
			RedemptionRate: raw.ArrivalRatePct,
		},
		Intervals: make([]ArrivalInterval, 0, len(raw.Intervals)),
	}
	report.Event.Slug = raw.EventSlug
	if report.Event.Slug == "" {
		report.Event.Slug = ev.Slug
	}
	report.Event.Title = raw.EventTitle
	if report.Event.Title == "" {
		report.Event.Title = ev.Title
	}
	if raw.Peak != nil {
		report.Peak = &ArrivalInterval{
			StartsAt:      raw.Peak.StartsAt,
			EndsAt:        raw.Peak.EndsAt,
			RedeemedCount: int(raw.Peak.RedeemedCount),
		}
	}
	for _, iv := range raw.Intervals {
		report.Intervals = append(report.Intervals, ArrivalInterval{
			StartsAt:      iv.StartsAt,
			EndsAt:        iv.EndsAt,
			RedeemedCount: int(iv.RedeemedCount),
		})
	}
	return report, nil
}
