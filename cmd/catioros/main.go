package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"cloud.google.com/go/storage"
	"github.com/LennonKP/catioros/internal/app"
	"github.com/LennonKP/catioros/internal/files"
	"github.com/LennonKP/catioros/internal/httpapi"
	"github.com/LennonKP/catioros/internal/postgres"
)

func main() {
	if err := run(); err != nil {
		slog.Error("catioros", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("configure DATABASE_URL")
	}
	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	devEmail := strings.TrimSpace(os.Getenv("DEV_LOGIN_EMAIL"))
	repo, err := postgres.Open(startup, dsn, devEmail != "")
	if err != nil {
		return err
	}
	defer repo.Close()
	if len(os.Args) == 2 && os.Args[1] == "migrate" {
		return repo.Migrate(startup)
	}
	if len(os.Args) != 1 {
		return errors.New("uso: catioros [migrate]")
	}

	port := envOr("PORT", "8080")
	baseURL := strings.TrimRight(envOr("APP_URL", "http://localhost:"+port), "/")
	origin, err := url.Parse(baseURL)
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" {
		return errors.New("APP_URL deve ser uma origem HTTP ou HTTPS")
	}
	loopback := origin.Hostname() == "localhost" || origin.Hostname() == "127.0.0.1" || origin.Hostname() == "::1"
	if origin.Scheme != "https" && !(loopback && origin.Scheme == "http") {
		return errors.New("APP_URL deve usar HTTPS fora do ambiente local")
	}
	if devEmail != "" && (!loopback || origin.Scheme != "http" || os.Getenv("K_SERVICE") != "") {
		return errors.New("DEV_LOGIN_EMAIL exige APP_URL de desenvolvimento em localhost")
	}
	adminEmail := strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_EMAIL"))
	if adminEmail == "" {
		adminEmail = devEmail
	}
	if adminEmail != "" {
		if err := repo.BootstrapAdmin(startup, adminEmail); err != nil {
			return err
		}
	}

	var fileStore app.FileStore
	switch bucket := os.Getenv("STORAGE_BUCKET"); {
	case bucket != "":
		client, err := storage.NewClient(startup)
		if err != nil {
			return err
		}
		defer client.Close()
		fileStore = files.NewCloud(client, bucket)
	case loopback:
		local, err := files.OpenLocal(envOr("UPLOAD_DIR", ".data/uploads"))
		if err != nil {
			return err
		}
		defer local.Close()
		fileStore = local
	default:
		return errors.New("configure STORAGE_BUCKET para guardar evidências")
	}

	team := app.NewTeam(repo, time.Now)
	auth, err := httpapi.NewAuth(startup, team, baseURL, os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"), devEmail)
	if err != nil {
		return err
	}
	host := ""
	if loopback {
		host = "127.0.0.1"
	}
	if origin.Hostname() == "::1" {
		host = "::1"
	}
	server := &http.Server{
		Addr:              net.JoinHostPort(host, port),
		Handler:           httpapi.New(app.NewAdoptions(repo, time.Now), app.NewFollowUp(repo, fileStore), team, auth, envOr("WEB_DIR", "web/dist")),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second,
	}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	slog.Info("Catioros disponível", "url", baseURL)
	select {
	case err := <-done:
		return fmt.Errorf("servidor HTTP: %w", err)
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
