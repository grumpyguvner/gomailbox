package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// API request metrics
	APIRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gomailbox_api_requests_total",
			Help: "Total number of API requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	APIRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gomailbox_api_request_duration_seconds",
			Help:    "API request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// Mail metrics
	MailsSentTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gomailbox_mails_sent_total",
			Help: "Total number of mails sent",
		},
		[]string{"user", "status"},
	)

	MailDeliveryDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "gomailbox_mail_delivery_duration_seconds",
			Help:    "Mail delivery duration in seconds",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60},
		},
	)

	AttachmentSizeBytes = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "gomailbox_attachment_size_bytes",
			Help:    "Size of email attachments in bytes",
			Buckets: []float64{1024, 10240, 102400, 1048576, 5242880, 10485760},
		},
	)

	// User metrics
	UsersTotal = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "gomailbox_users_total",
			Help: "Total number of users",
		},
	)

	DomainsTotal = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "gomailbox_domains_total",
			Help: "Total number of domains",
		},
	)

	AliasesTotal = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "gomailbox_aliases_total",
			Help: "Total number of aliases",
		},
	)

	// Queue metrics
	QueueDepth = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "gomailbox_queue_depth",
			Help: "Current queue depth by status",
		},
		[]string{"status"},
	)

	// Authentication metrics
	AuthenticationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gomailbox_authentications_total",
			Help: "Total number of authentication attempts",
		},
		[]string{"status"},
	)

	// Rate limiting metrics
	RateLimitExceeded = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gomailbox_rate_limit_exceeded_total",
			Help: "Total number of rate limit exceeded events",
		},
		[]string{"type", "endpoint"},
	)

	// Database metrics
	DatabaseConnections = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "gomailbox_database_connections",
			Help: "Current database connections",
		},
		[]string{"state"},
	)

	DatabaseQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gomailbox_database_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1},
		},
		[]string{"query_type"},
	)

	// Dovecot client metrics
	DoveadmRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gomailbox_doveadm_requests_total",
			Help: "Total number of doveadm requests",
		},
		[]string{"command", "status"},
	)

	DoveadmRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gomailbox_doveadm_request_duration_seconds",
			Help:    "Doveadm request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"command"},
	)

	// Error metrics
	ErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gomailbox_errors_total",
			Help: "Total number of errors",
		},
		[]string{"type", "component"},
	)

	// Quota metrics
	UserQuotaUsageBytes = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "gomailbox_user_quota_usage_bytes",
			Help: "User quota usage in bytes",
		},
		[]string{"user"},
	)

	UserQuotaLimitBytes = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "gomailbox_user_quota_limit_bytes",
			Help: "User quota limit in bytes",
		},
		[]string{"user"},
	)
)

// RecordAPIRequest records an API request metric
func RecordAPIRequest(method, endpoint, status string) {
	APIRequestsTotal.WithLabelValues(method, endpoint, status).Inc()
}

// RecordMailSent records a mail sent metric
func RecordMailSent(user, status string) {
	MailsSentTotal.WithLabelValues(user, status).Inc()
}

// RecordAuthentication records an authentication attempt
func RecordAuthentication(status string) {
	AuthenticationsTotal.WithLabelValues(status).Inc()
}

// RecordRateLimitExceeded records a rate limit exceeded event
func RecordRateLimitExceeded(limitType, endpoint string) {
	RateLimitExceeded.WithLabelValues(limitType, endpoint).Inc()
}

// RecordError records an error
func RecordError(errorType, component string) {
	ErrorsTotal.WithLabelValues(errorType, component).Inc()
}

// RecordDoveadmRequest records a doveadm request
func RecordDoveadmRequest(command, status string) {
	DoveadmRequestsTotal.WithLabelValues(command, status).Inc()
}