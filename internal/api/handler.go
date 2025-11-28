package api

import (
	"encoding/json"
	"net/http"
)

func (a *API) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	metrics, err := a.Collector.CollectAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(metrics)
}
