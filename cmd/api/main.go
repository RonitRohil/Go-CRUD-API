// Command api is the entrypoint that wires config, the DB connection, the
// repository, and the HTTP handlers together, then starts listening. Kept
// deliberately thin — all real logic lives in internal/.
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ronitrohil/go-crud-api/internal/config"
	"github.com/ronitrohil/go-crud-api/internal/db"
	"github.com/ronitrohil/go-crud-api/internal/handlers"
	"github.com/ronitrohil/go-crud-api/internal/repository"
)

func main() {
	cfg := config.Load()
	log.Printf("starting go-crud-api (%s)", cfg)

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	taskRepo := repository.NewPostgresTaskRepository(database)
	taskHandler := handlers.NewTaskHandler(taskRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthCheck)
	taskHandler.Routes(mux)

	handler := loggingMiddleware(recoverMiddleware(mux))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

// loggingMiddleware logs method, path, status, and duration for every
// request — the minimum observability you'd expect in any real service.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusRecordingWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s %d %v", r.Method, r.URL.Path, sw.status, time.Since(start))
	})
}

// recoverMiddleware ensures a panic in any single request handler returns a
// 500 to that one client instead of crashing the whole process.
func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// statusRecordingWriter wraps http.ResponseWriter so middleware can observe
// the status code a downstream handler wrote (ResponseWriter has no getter
// for it otherwise).
type statusRecordingWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusRecordingWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
