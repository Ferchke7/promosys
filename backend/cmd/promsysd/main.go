package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Ferchke7/promosys/backend/internal/domain"
	"github.com/Ferchke7/promosys/backend/internal/engine"
)

const maxJSONBodyBytes = 64 * 1024

type ipBucket struct {
	tokens     float64
	lastRefill time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*ipBucket
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{buckets: make(map[string]*ipBucket)}
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, ok := rl.buckets[key]
	if !ok {
		rl.buckets[key] = &ipBucket{tokens: 49, lastRefill: now}
		return true
	}
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens = min(50, b.tokens+elapsed*15.0)
	b.lastRefill = now
	if b.tokens < 1.0 {
		return false
	}
	b.tokens -= 1.0
	return true
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	addr := os.Getenv("PROMSYS_GO_ADDR")
	if addr == "" {
		port := os.Getenv("GO_PORT")
		if port == "" {
			port = "18080"
		}
		addr = "127.0.0.1:" + port
	}

	dataDir := os.Getenv("PROMSYS_DATA_DIR")
	if dataDir == "" {
		dataDir = "/tmp/promsys-data"
	}

	plant := engine.NewPlantEngine(dataDir)
	plant.Start()
	defer plant.Stop()

	limiter := newRateLimiter()
	var reqSeq atomic.Uint64

	mux := http.NewServeMux()

	decodeBody := func(w http.ResponseWriter, r *http.Request, dst any) bool {
		r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
		dec := json.NewDecoder(r.Body)
		if err := dec.Decode(dst); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return false
		}
		return true
	}

	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"service": "promsysd-go-industrial-core",
			"version": "2.4.0",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("/api/v1/metrics", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		setCORS(w)
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(plant.FormatPrometheusMetrics()))
	})

	mux.HandleFunc("/api/v1/export/orders.csv", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		setCORS(w)
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="promsys_orders_report.csv"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(plant.ExportOrdersCSV())
	})

	mux.HandleFunc("/api/v1/export/shift-report.csv", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		setCORS(w)
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="promsys_shift_oee_report.csv"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(plant.ExportShiftReportCSV())
	})

	mux.HandleFunc("/api/v1/state", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		writeJSON(w, http.StatusOK, plant.Snapshot())
	})

	mux.HandleFunc("/api/v1/stream", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache, no-transform")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		setCORS(w)

		sub := plant.SubscribeSSE()
		defer plant.UnsubscribeSSE(sub)

		if initRaw, err := json.Marshal(plant.Snapshot()); err == nil {
			fmt.Fprintf(w, "event: snapshot\ndata: %s\n\n", initRaw)
			flusher.Flush()
		}

		heartbeat := time.NewTicker(15 * time.Second)
		defer heartbeat.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case msg, open := <-sub:
				if !open {
					return
				}
				if _, err := fmt.Fprintf(w, "event: snapshot\ndata: %s\n\n", msg); err != nil {
					return
				}
				flusher.Flush()
			case <-heartbeat.C:
				if _, err := fmt.Fprintf(w, ": keepalive\n\n"); err != nil {
					return
				}
				flusher.Flush()
			}
		}
	})

	mux.HandleFunc("/api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
			return
		}
		var in engine.CreateOrderInput
		if !decodeBody(w, r, &in) {
			return
		}
		wo, err := plant.CreateOrder(in)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"order":    wo,
			"snapshot": plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/bom", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
			return
		}
		var in engine.CreateBOMInput
		if !decodeBody(w, r, &in) {
			return
		}
		bom, err := plant.CreateProductBOM(in)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"product":  bom,
			"snapshot": plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/cmms/action", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var in engine.CMMSActionInput
		if !decodeBody(w, r, &in) {
			return
		}
		if err := plant.ExecuteCMMSAction(in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"snapshot": plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/aps/solve", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var in engine.SolveInput
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)).Decode(&in)
		res := plant.SolveSchedule(in)
		writeJSON(w, http.StatusOK, map[string]any{
			"schedule": res,
			"snapshot": plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/machines/fault", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var in engine.MachineFaultInput
		if !decodeBody(w, r, &in) {
			return
		}
		m, err := plant.ToggleMachineFault(in)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"machine":  m,
			"snapshot": plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/mes/action", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var in engine.MESActionInput
		if !decodeBody(w, r, &in) {
			return
		}
		if err := plant.ExecuteMESAction(in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"snapshot": plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/wms/action", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var in engine.WMSActionInput
		if !decodeBody(w, r, &in) {
			return
		}
		if err := plant.ExecuteWMSAction(in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"snapshot": plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/qms/inspect", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var in engine.InspectInput
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)).Decode(&in)
		qc := plant.RunInspection(in)
		writeJSON(w, http.StatusOK, map[string]any{
			"inspection": qc,
			"snapshot":   plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/erp/sync", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		rec := plant.SyncERP()
		writeJSON(w, http.StatusOK, map[string]any{
			"sync":     rec,
			"snapshot": plant.Snapshot(),
		})
	})

	mux.HandleFunc("/api/v1/traceability", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		q := r.URL.Query().Get("id")
		writeJSON(w, http.StatusOK, plant.GetTraceability(q))
	})

	mux.HandleFunc("/api/v1/pilot", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var in domain.PilotLead
		if !decodeBody(w, r, &in) {
			return
		}
		lead := plant.SubmitPilotLead(in)
		writeJSON(w, http.StatusCreated, lead)
	})

	mux.HandleFunc("/api/v1/reset", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeJSON(w, http.StatusOK, plant.ResetDemo())
	})

	// Production Middleware: Panic Recovery + Request-ID + Write Rate Limiter
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := fmt.Sprintf("req-%d", reqSeq.Add(1))
		w.Header().Set("X-Request-Id", reqID)

		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered", "reqId", reqID, "err", rec)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			}
		}()

		if r.Method == http.MethodPost {
			ip := r.Header.Get("X-Forwarded-For")
			if ip == "" {
				ip = r.RemoteAddr
			}
			if !limiter.allow(ip) {
				writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
				return
			}
		}

		mux.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	logger.Info("promsysd started", "addr", addr, "dataDir", dataDir)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("promsysd server failed", "err", err)
		os.Exit(1)
	}
}

func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	setCORS(w)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
