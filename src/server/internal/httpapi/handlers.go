package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"ugv-pet/server-go/internal/domain"
	"ugv-pet/server-go/internal/store"
)

func (s *Service) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	var batch domain.TelemetryBatch
	if err := json.NewDecoder(r.Body).Decode(&batch); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if batch.RobotID == "" || batch.DeviceID == "" || batch.BootID == "" {
		http.Error(w, "robot_id/device_id/boot_id required", http.StatusBadRequest)
		return
	}
	if batch.SeqTo < batch.SeqFrom {
		http.Error(w, "seq_to must be >= seq_from", http.StatusBadRequest)
		return
	}

	st := s.dom.ApplyTelemetry(batch)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(st)
}

func (s *Service) handleGetState(w http.ResponseWriter, r *http.Request) {
	robotID := chi.URLParam(r, "robotID")

	st, ok := s.st.GetState(robotID)
	if !ok {
		http.Error(w, "robot not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(st)
}

func (s *Service) handleEnqueueCommand(w http.ResponseWriter, r *http.Request) {
	robotID := chi.URLParam(r, "robotID")

	var req struct {
		Type   string         `json:"type"`
		Params map[string]any `json:"params"`
		TTLsec uint64         `json:"ttl_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if req.Type == "" {
		http.Error(w, "type required", http.StatusBadRequest)
		return
	}

	cmd := domain.Command{
		CommandID: uuid.NewString(),
		RobotID:   robotID,
		CreatedAt: time.Now().UTC(),
		Type:      req.Type,
		Params:    req.Params,
		TTLsec:    req.TTLsec,
	}

	s.st.EnqueueCommand(cmd)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cmd)
}

func (s *Service) handlePollCommand(w http.ResponseWriter, r *http.Request) {
	robotID := r.URL.Query().Get("robot_id")
	if robotID == "" {
		http.Error(w, "robot_id required", http.StatusBadRequest)
		return
	}

	wait := 25 * time.Second
	cmd, err := s.st.DequeueCommand(robotID, wait)
	if err != nil {
		if err == store.ErrNoCommand {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cmd)
}

func (s *Service) handleAck(w http.ResponseWriter, r *http.Request) {
	robotID := chi.URLParam(r, "robotID")

	var req struct {
		CommandID string `json:"command_id"`
		Status    string `json:"status"` // ok|error
		Reason    string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if req.CommandID == "" {
		http.Error(w, "command_id required", http.StatusBadRequest)
		return
	}
	if req.Status == "" {
		req.Status = "ok"
	}

	s.st.AddAck(domain.CommandAck{
		CommandID: req.CommandID,
		RobotID:   robotID,
		AckAt:     time.Now().UTC(),
		Status:    req.Status,
		Reason:    req.Reason,
	})

	w.WriteHeader(http.StatusNoContent)
}
