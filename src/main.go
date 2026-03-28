package main

import (
	"log"
	"net/http"
	"os"
	"strings"
)

// ListenAndServe rejects a bare port number ("6950"); it must be ":6950" or "host:port".
func normalizeListenAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return addr
	}
	if strings.HasPrefix(addr, ":") {
		return addr
	}
	for _, r := range addr {
		if r < '0' || r > '9' {
			return addr
		}
	}
	return ":" + addr
}

func main() {
	LoadConfig()
	if err := loadDashboardTemplate(); err != nil {
		log.Fatal(err)
	}

	serverPort, found := os.LookupEnv("SERVER_PORT")
	if !found {
		log.Fatalf("SERVER_PORT is not set")
	}
	serverPort = normalizeListenAddr(serverPort)

	client := NewCoolifyClientFromEnv()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleIndex(client))

	err := http.ListenAndServe(serverPort, mux)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
