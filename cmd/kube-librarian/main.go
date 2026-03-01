package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

        "github.com/prometheus/client_golang/prometheus"
        "github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/undeadops/kube-librarian/internal/metrics"
)

const (
	appName = "kube-librarian"
)

var (
	port         string
	enableFluxHelmRelease bool
	enableAwsEksStats bool
	enableDeployments bool
	debug        bool
	version      string
)

func main() {
	flag.StringVar(&port, "port", getEnv("PORT", "5000"), "port to listen on")
	flag.BoolVar(&debug, "debug", getEnvBool("DEBUG", false), "Enable debug mode")
	flag.BoolVar(&enableFluxHelmRelease, "fluxHelmrelease", getEnvBool("FLUX_HELMRELEASE", false), "Enable Gathering Metrics for Flux HelmRelease objects")
	flag.BoolVar(&enableAwsEksStats, "awsEksStats", getEnvBool("AWS_EKS_STATS", false), "Enable Gathering AWS EKS Statistics and AWS Addon Updates")
	flag.BoolVar(&enableDeployments, "deployments", getEnvBool("DEPLOYMENTS", true), "Enable Gathering Kubernetes Deployment Stats")

	// Parse flags
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level: slog.LevelInfo,
	})).With(
		slog.String("app", appName),
		slog.String("version", version),
	)
	
	logger.Info("Starting Server...", slog.String("port", port))

	reg := prometheus.NewRegistry()
	
	if enableDeployments {
		deploy := metrics.NewDeploymentMetrics(reg)
		metrics.WatchDeployments(deploy)
	}

	srv := http.NewServeMux()
	srv.HandleFunc("/ping", ok)
	srv.HandleFunc("/", ok)
	srv.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	server := &http.Server{
		Addr:    ":" + port,
		Handler: srv,
	}

	// Run server in the background
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Server error")
		}
	}()

	// Listen for the interrupt signal
	<-ctx.Done()

	// Create shutdown context with 30-second timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Trigger graceful shutdown
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error(err.Error())
	}
	logger.Info("Shutting down server...")
}

func ok(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "OK")
}

// Helper functions to get environment variables with default values
func getEnv(key string, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return defaultVal
}

func getEnvBool(key string, defaultVal bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		return value == "true" || value == "1" || value == "yes"
	}

	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if value, exists := os.LookupEnv(key); exists {
		var intValue int
		_, err := fmt.Sscanf(value, "%d", &intValue)
		if err == nil {
			return intValue
		}
	}
	return defaultVal
}
