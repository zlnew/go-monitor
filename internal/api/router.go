package api

import (
	"go/monitor/internal/core"
)

type API struct {
	Collector CollectorInterface
}

type CollectorInterface interface {
	CollectAll() (*core.MetricsResponse, error)
}

func NewAPI(c CollectorInterface) *API {
	return &API{Collector: c}
}
