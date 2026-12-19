package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ferchke7/promosys/backend/internal/domain"
	"github.com/Ferchke7/promosys/backend/internal/engine"
)

func main() {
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

	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"service": "promsysd-go-industrial-core",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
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

		// Send immediate initial state frame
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
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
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

	mux.HandleFunc("/api/v1/aps/solve", func(w http.ResponseWriter, r *http.Request) {
		plant.RecordAPICall()
		if r.Method == http.MethodOptions {
			setCORS(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var in engine.SolveInput
		_ = json.NewDecoder(r.Body).Decode(&in)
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
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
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
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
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
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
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
		_ = json.NewDecoder(r.Body).Decode(&in)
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
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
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

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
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

	log.Printf("[promsysd] Go Industrial Core listening on http://%s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[promsysd] server failed: %v", err)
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
