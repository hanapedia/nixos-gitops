package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"path/filepath"

	"github.com/hanapedia/nixos-gitops/internal/gitrepo"
	"github.com/hanapedia/nixos-gitops/internal/nix"
	"github.com/hanapedia/nixos-gitops/internal/state"
	"github.com/hanapedia/nixos-gitops/pkg/config"
)

type Agent struct {
	cfg *config.Config
	log *slog.Logger

	// run control
	mu      sync.Mutex // protects running
	running bool

	// trigger channel for immediate runs:
	// size=1 so we can tell if a request is already queued
	syncReq chan struct{}

	httpSrv *http.Server
}

func New(cfg *config.Config, log *slog.Logger) *Agent {
	if log == nil {
		log = slog.Default()
	}
	return &Agent{
		cfg:     cfg,
		log:     log,
		syncReq: make(chan struct{}, 1),
	}
}

func (a *Agent) Start(ctx context.Context) error {
	interval, err := time.ParseDuration(zeroDefault(a.cfg.PollInterval, "2m"))
	if err != nil {
		return fmt.Errorf("invalid poll_interval: %w", err)
	}

	// start HTTP server
	if err := a.startHTTP(ctx); err != nil {
		return err
	}

	// initial sync (non-blocking for HTTP: we still do it inline here)
	a.runSync(ctx)

	t := time.NewTicker(interval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			_ = a.shutdownHTTP(context.Background())
			return ctx.Err()

		case <-t.C:
			a.runSync(ctx)

		case <-a.syncReq:
			// immediate sync requested; do it once
			a.runSync(ctx)
		}
	}
}

// runSync serializes sync execution and drops if already running.
// It never runs a second instance concurrently.
func (a *Agent) runSync(ctx context.Context) {
	if !a.tryStart() {
		// already running; drop this trigger
		a.log.Debug("sync already in progress; skipping")
		return
	}
	defer a.finish()

	// === Git: ensure up-to-date ===
	r, err := gitrepo.OpenOrClone(a.cfg.Workdir, a.cfg.RepoURL, a.cfg.Branch)
	if err != nil {
		a.log.Error("git open/clone failed", "err", err)
		return
	}
	commit, changed, err := gitrepo.FetchAndCheckout(r, a.cfg.Branch)
	if err != nil {
		a.log.Error("git fetch/checkout failed", "err", err)
		return
	}

	stPath := filepath.Join(a.cfg.Workdir, ".nixgitops-state.json")
	st, _ := state.Load(stPath)
	if !changed && st != nil && st.LastDeployedCommit == commit {
		a.log.Info("no changes; up to date", "commit", commit)
		return
	}

	a.log.Info("change detected; building", "commit", commit, "host", a.cfg.Host)

	// === Build ===
	buildTimeout, _ := time.ParseDuration(zeroDefault(a.cfg.BuildTimeout, "30m"))
	buildCtx, cancelBuild := context.WithTimeout(ctx, buildTimeout)
	if err := nix.BuildToplevel(buildCtx, a.cfg.Workdir, a.cfg.Host, a.cfg.ExtraEnv); err != nil {
		cancelBuild()
		a.log.Error("nix build failed", "err", err)
		return
	}
	cancelBuild()

	// === Switch (no-build) ===
	switchTimeout, _ := time.ParseDuration(zeroDefault(a.cfg.SwitchTimeout, "10m"))
	switchCtx, cancelSwitch := context.WithTimeout(ctx, switchTimeout)
	if err := nix.SwitchNoBuild(switchCtx, a.cfg.Workdir, a.cfg.Host, a.cfg.Sudo, a.cfg.ExtraEnv); err != nil {
		cancelSwitch()
		a.log.Error("nixos-rebuild switch failed", "err", err)
		return
	}
	cancelSwitch()

	// === Persist state ===
	if err := state.Save(stPath, &state.State{
		LastDeployedCommit: commit,
		LastSyncAt:         time.Now(),
	}); err != nil {
		a.log.Error("save state failed", "err", err)
		return
	}

	a.log.Info("deployed", "commit", commit)
}

func (a *Agent) tryStart() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running {
		return false
	}
	a.running = true
	return true
}

func (a *Agent) finish() {
	a.mu.Lock()
	a.running = false
	a.mu.Unlock()
}

func (a *Agent) isRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.running
}

// --- HTTP server for immediate sync requests ---

func (a *Agent) startHTTP(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/sync", a.handleSync)
	mux.HandleFunc("/healthz", a.handleHealthz) // <-- new

	srv := &http.Server{
		Addr:    a.cfg.HTTPListen,
		Handler: mux,
	}
	a.httpSrv = srv

	go func() {
		a.log.Info("http server listening", "addr", a.cfg.HTTPListen)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.log.Error("http server error", "err", err)
		}
	}()

	// Tie shutdown to context
	go func() {
		<-ctx.Done()
		_ = a.shutdownHTTP(context.Background())
	}()

	return nil
}

func (a *Agent) shutdownHTTP(ctx context.Context) error {
	if a.httpSrv == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err := a.httpSrv.Shutdown(shutdownCtx)
	a.httpSrv = nil
	return err
}

func (a *Agent) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// If a sync is currently running, do NOT queue another.
	if a.isRunning() {
		http.Error(w, "sync already in progress", http.StatusConflict) // 409
		return
	}

	// Try to enqueue a sync request. Non-blocking; if the buffer is full (already scheduled),
	// report 409 to avoid back-to-back runs once current finishes.
	select {
	case a.syncReq <- struct{}{}:
		w.WriteHeader(http.StatusAccepted) // 202
		_, _ = w.Write([]byte("sync scheduled"))
	default:
		http.Error(w, "sync already scheduled or in progress", http.StatusConflict) // 409
	}
}

func (a *Agent) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stPath := filepath.Join(a.cfg.Workdir, ".nixgitops-state.json")
	st, _ := state.Load(stPath)

	resp := map[string]any{
		"running":            a.isRunning(),
		"lastDeployedCommit": "",
		"lastSyncAt":         nil,
	}

	if st != nil {
		resp["lastDeployedCommit"] = st.LastDeployedCommit
		resp["lastSyncAt"] = st.LastSyncAt
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func zeroDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
