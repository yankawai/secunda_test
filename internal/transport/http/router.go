package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"taskforge/internal/security"
)

type Metrics struct {
	Requests *prometheus.CounterVec
	Duration *prometheus.HistogramVec
}

func NewMetrics(registry *prometheus.Registry) Metrics {
	metrics := Metrics{
		Requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests by method, path, and status.",
		}, []string{"method", "path", "status"}),
		Duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration by method and path.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),
	}
	registry.MustRegister(metrics.Requests, metrics.Duration)
	return metrics
}

func NewRouter(handler Handler, tokens security.TokenManager, limiter *RateLimiter, registry *prometheus.Registry) http.Handler {
	metrics := NewMetrics(registry)
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(MetricsMiddleware(metrics.Requests, metrics.Duration))
	router.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

	router.Route("/api/v1", func(r chi.Router) {
		r.Post("/register", handler.register)
		r.Post("/login", handler.login)

		r.Group(func(private chi.Router) {
			private.Use(AuthMiddleware(tokens))
			private.Use(RateLimitMiddleware(limiter))
			private.Post("/teams", handler.createTeam)
			private.Get("/teams", handler.listTeams)
			private.Post("/teams/{id}/invite", handler.invite)
			private.Post("/tasks", handler.createTask)
			private.Get("/tasks", handler.listTasks)
			private.Put("/tasks/{id}", handler.updateTask)
			private.Get("/tasks/{id}/history", handler.taskHistory)
			private.Get("/reports/team-summary", handler.teamSummary)
			private.Get("/reports/top-creators", handler.topCreators)
			private.Get("/reports/invalid-assignees", handler.invalidAssignees)
		})
	})
	return router
}
