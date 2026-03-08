package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gorilla/mux"
)

// Flag to simulate readiness failure (used in the probes lesson)
var isReady atomic.Bool

func main() {
	isReady.Store(true)

	port := getEnv("APP_PORT", "8080")
	appName := getEnv("APP_NAME", "k8s-lab-app")
	appVersion := getEnv("APP_VERSION", "1.0.0")

	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		fmt.Fprintf(w,
			"🚀 %s (%s)\n📦 Pod: %s\n🕐 Time: %s\n",
			appName, appVersion, hostname, time.Now().Format(time.RFC3339),
		)
	}).Methods("GET")

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	}).Methods("GET")

	r.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		if isReady.Load() {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "READY")
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, "NOT READY")
		}
	}).Methods("GET")

	r.HandleFunc("/ready/toggle", func(w http.ResponseWriter, r *http.Request) {
		newState := !isReady.Load()
		isReady.Store(newState)
		fmt.Fprintf(w, "Readiness: %v", newState)
	}).Methods("POST")

	r.HandleFunc("/stress", func(w http.ResponseWriter, r *http.Request) {
		durationStr := r.URL.Query().Get("duration")
		durationMs, err := strconv.ParseInt(durationStr, 10, 64)
		if err != nil || durationMs <= 0 {
			durationMs = 5000
		}

		end := time.Now().Add(time.Duration(durationMs) * time.Millisecond)
		var counter float64

		for time.Now().Before(end) {
			counter += math.Sqrt(counter)
		}

		fmt.Fprintf(w, "Stress completed: %dms | iterations: %.0f", durationMs, counter)
	}).Methods("GET")

	r.HandleFunc("/env", func(w http.ResponseWriter, r *http.Request) {
		var lines []string
		for _, env := range os.Environ() {
			if strings.HasPrefix(env, "APP_") {
				lines = append(lines, env)
			}
		}
		if len(lines) == 0 {
			fmt.Fprint(w, "No APP_* variables found")
			return
		}
		fmt.Fprint(w, strings.Join(lines, "\n"))
	}).Methods("GET")

	r.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		dataDir := getEnv("DATA_DIR", "/data")
		filePath := dataDir + "/notes.txt"

		content, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Fprintf(w, "File %s not found", filePath)
			return
		}
		fmt.Fprint(w, string(content))
	}).Methods("GET")

	r.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		dataDir := getEnv("DATA_DIR", "/data")
		filePath := dataDir + "/notes.txt"

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Error reading body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// Create directory if it doesn't exist
		os.MkdirAll(dataDir, 0755)

		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			http.Error(w, "Error opening file", http.StatusInternalServerError)
			return
		}
		defer f.Close()

		f.WriteString(string(body) + "\n")
		fmt.Fprintf(w, "Saved to %s", filePath)
	}).Methods("POST")

	log.Printf("🚀 %s (%s) running on port %s", appName, appVersion, port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
