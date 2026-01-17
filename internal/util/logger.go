package utils

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

type ResponseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (rw *ResponseWriter) WriteHeader(status_code int) {
	rw.status = status_code
	rw.ResponseWriter.WriteHeader(status_code)
}

func (rw *ResponseWriter) Write(b []byte) (int, error) {
	if rw.status == 0 {
		rw.status = http.StatusOK
	}
	n, err := rw.ResponseWriter.Write(b)
	rw.bytes += n
	return n, err
}

// LogLevel represents logging severity
type LogLevel string

const (
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// StructuredLog represents a structured log entry
type StructuredLog struct {
	Level      LogLevel               `json:"level"`
	Timestamp  string                 `json:"timestamp"`
	Message    string                 `json:"message"`
	RequestID  string                 `json:"request_id,omitempty"`
	Method     string                 `json:"method,omitempty"`
	Path       string                 `json:"path,omitempty"`
	StatusCode int                    `json:"status_code,omitempty"`
	Latency    string                 `json:"latency,omitempty"`
	ClientIP   string                 `json:"client_ip,omitempty"`
	UserAgent  string                 `json:"user_agent,omitempty"`
	Error      string                 `json:"error,omitempty"`
	Extra      map[string]interface{} `json:"extra,omitempty"`
}

// LoggerConfig holds logger configuration
type LoggerConfig struct {
	UseStructuredLogs bool
	SkipPaths         []string
	LogRequestBody    bool
	LogResponseBody   bool
}

func getClientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// getLogLevel determines log level based on status code
func getLogLevel(status int) LogLevel {
	switch {
	case status >= 500:
		return LogLevelError
	case status >= 400:
		return LogLevelWarn
	default:
		return LogLevelInfo
	}
}

// LoggerWithConfig provides configurable logging
func LoggerWithConfig(config LoggerConfig) func(http.Handler) http.Handler {
	skip := make(map[string]struct{}, len(config.SkipPaths))
	for _, p := range config.SkipPaths {
		skip[p] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := skip[r.URL.Path]; ok {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()
			rw := &ResponseWriter{ResponseWriter: w}

			next.ServeHTTP(rw, r)

			latency := time.Since(start)
			status := rw.status
			if status == 0 {
				status = http.StatusOK
			}

			path := r.URL.Path
			if r.URL.RawQuery != "" {
				path += "?" + r.URL.RawQuery
			}

			requestID := r.Header.Get("X-Request-ID")
			clientIP := getClientIP(r)
			userAgent := r.UserAgent()

			if config.UseStructuredLogs {
				entry := StructuredLog{
					Level:      getLogLevel(status),
					Timestamp:  start.Format(time.RFC3339),
					Message:    "HTTP Request",
					RequestID:  requestID,
					Method:     r.Method,
					Path:       path,
					StatusCode: status,
					Latency:    latency.String(),
					ClientIP:   clientIP,
					UserAgent:  userAgent,
				}
				b, _ := json.Marshal(entry)
				log.Println(string(b))
				return
			}

			// Console logging with colors from colors.go
			statusColor := GetStatusColor(status)
			methodColor := GetMethodColor(r.Method)

			log.Printf(
				"[HTTP] %s |%s %3d %s| %13v | %15s | %s | %s %-7s %s %s",
				start.Format("2006/01/02 - 15:04:05"),
				statusColor, status, ColorReset,
				latency,
				clientIP,
				requestID,
				methodColor, r.Method, ColorReset,
				path,
			)
		})
	}
}
