package gateway

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	pb "github.com/kalyankumarkonduru/polaris/gen/polaris/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Handler provides HTTP handlers that proxy to the gRPC PolarisService.
type Handler struct {
	grpc pb.PolarisServiceClient
}

// NewHandler creates a Handler backed by the given gRPC client.
func NewHandler(client pb.PolarisServiceClient) *Handler {
	return &Handler{grpc: client}
}

func writeJSON(w http.ResponseWriter, status int, msg interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(msg)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

// policyName extracts the policy name from the URL path.
// Expected patterns: /api/v1/policies/{name} or /api/v1/policies/{name}/state etc.
func policyName(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/api/v1/policies/"), "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

// ListPolicies handles GET /api/v1/policies
func (h *Handler) ListPolicies(w http.ResponseWriter, r *http.Request) {
	namespace := r.URL.Query().Get("namespace")
	resp, err := h.grpc.ListScalingPolicies(r.Context(), &pb.ListScalingPoliciesRequest{
		Namespace: namespace,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// CreatePolicy handles POST /api/v1/policies
func (h *Handler) CreatePolicy(w http.ResponseWriter, r *http.Request) {
	var policy pb.ScalingPolicyProto
	if err := json.NewDecoder(r.Body).Decode(&policy); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	resp, err := h.grpc.CreateScalingPolicy(r.Context(), &pb.CreateScalingPolicyRequest{
		Policy: &policy,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

// GetPolicy handles GET /api/v1/policies/{name}
func (h *Handler) GetPolicy(w http.ResponseWriter, r *http.Request) {
	name := policyName(r.URL.Path)
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		namespace = "default"
	}
	resp, err := h.grpc.GetScalingPolicy(r.Context(), &pb.GetScalingPolicyRequest{
		Name:      name,
		Namespace: namespace,
	})
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// UpdatePolicy handles PUT /api/v1/policies/{name}
func (h *Handler) UpdatePolicy(w http.ResponseWriter, r *http.Request) {
	var policy pb.ScalingPolicyProto
	if err := json.NewDecoder(r.Body).Decode(&policy); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	name := policyName(r.URL.Path)
	policy.Name = name
	if policy.Namespace == "" {
		policy.Namespace = "default"
	}
	resp, err := h.grpc.UpdateScalingPolicy(r.Context(), &pb.UpdateScalingPolicyRequest{
		Policy: &policy,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// DeletePolicy handles DELETE /api/v1/policies/{name}
func (h *Handler) DeletePolicy(w http.ResponseWriter, r *http.Request) {
	name := policyName(r.URL.Path)
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		namespace = "default"
	}
	_, err := h.grpc.DeleteScalingPolicy(r.Context(), &pb.DeleteScalingPolicyRequest{
		Name:      name,
		Namespace: namespace,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GetScalingState handles GET /api/v1/policies/{name}/state
func (h *Handler) GetScalingState(w http.ResponseWriter, r *http.Request) {
	name := policyName(r.URL.Path)
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		namespace = "default"
	}
	resp, err := h.grpc.GetScalingState(r.Context(), &pb.GetScalingStateRequest{
		Name:      name,
		Namespace: namespace,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// GetScalingHistory handles GET /api/v1/policies/{name}/history
func (h *Handler) GetScalingHistory(w http.ResponseWriter, r *http.Request) {
	name := policyName(r.URL.Path)
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		namespace = "default"
	}
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	var from, to *timestamppb.Timestamp
	if f := r.URL.Query().Get("from"); f != "" {
		if t, err := time.Parse(time.RFC3339, f); err == nil {
			from = timestamppb.New(t)
		}
	}
	if t := r.URL.Query().Get("to"); t != "" {
		if parsed, err := time.Parse(time.RFC3339, t); err == nil {
			to = timestamppb.New(parsed)
		}
	}

	resp, err := h.grpc.GetScalingHistory(r.Context(), &pb.GetScalingHistoryRequest{
		Name:      name,
		Namespace: namespace,
		Limit:     int32(limit),
		From:      from,
		To:        to,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// TriggerOverride handles POST /api/v1/policies/{name}/override
func (h *Handler) TriggerOverride(w http.ResponseWriter, r *http.Request) {
	name := policyName(r.URL.Path)
	var req struct {
		Namespace string `json:"namespace"`
		Replicas  int32  `json:"replicas"`
		Duration  string `json:"duration"`
		Reason    string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = "default"
	}
	resp, err := h.grpc.TriggerOverride(r.Context(), &pb.TriggerOverrideRequest{
		Name:      name,
		Namespace: req.Namespace,
		Replicas:  req.Replicas,
		Duration:  req.Duration,
		Reason:    req.Reason,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// AlertmanagerWebhook handles POST /api/v1/webhooks/alertmanager
func (h *Handler) AlertmanagerWebhook(w http.ResponseWriter, r *http.Request) {
	var payload pb.AlertmanagerPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	resp, err := h.grpc.AlertmanagerWebhook(r.Context(), &payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
