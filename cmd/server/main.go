package main

import (
	"log"
	"net/http"

	"go/monitor/internal/api"
	"go/monitor/internal/collector"
)

func main() {
	coll := collector.NewCollector()
	apiHandler := api.NewAPI(coll)

	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", apiHandler.MetricsHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	log.Println("Server listening on :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}
