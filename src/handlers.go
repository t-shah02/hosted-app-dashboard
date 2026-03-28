package main

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"
)

type dashboardPageData struct {
	DashboardResponse
	RenderedAt time.Time
}

func handleIndex(client *CoolifyClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
		defer cancel()

		data := client.FetchDashboard(ctx)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		applyCacheControl(w)
		page := dashboardPageData{
			DashboardResponse: data,
			RenderedAt:        time.Now(),
		}
		if err := dashboardTpl.Execute(w, page); err != nil {
			log.Printf("dashboard template: %v", err)
		}
	}
}

func applyCacheControl(w http.ResponseWriter) {
	if !cacheMaxAgeConfigured {
		return
	}
	w.Header().Set("Cache-Control", "private, max-age="+strconv.Itoa(cacheMaxAgeSeconds))
}
