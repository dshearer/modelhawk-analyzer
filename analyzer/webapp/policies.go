package webapp

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/dylan/modelhawk-analyzer/analyzer/mherrors"
)

// PolicyRequest is the request payload for creating/updating policies
type PolicyRequest struct {
	Policy string `json:"policy"`
}

// ListMessagePolicies returns all message policies (with pagination).
func (h *DataHandler) ListMessagePolicies(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)
	offset := (page - 1) * perPage

	total, err := h.policySvc.CountMessagePolicies(r.Context())
	if err != nil {
		h.logger.Printf("count message policies error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	items, err := h.policySvc.GetAllMessagePolicies(r.Context(), perPage, offset)
	if err != nil {
		h.logger.Printf("list message policies error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := writeJSON(w, http.StatusOK, listResult{
		Items:      items,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: int(math.Ceil(float64(total) / float64(perPage))),
	}); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// GetMessagePolicy returns a single message policy by ID.
func (h *DataHandler) GetMessagePolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.GetMessagePolicy(r.Context(), id)

	if err != nil {
		if errors.Is(err, mherrors.ErrNotFound) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("get message policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// CreateMessagePolicy creates a new message policy.
func (h *DataHandler) CreateMessagePolicy(w http.ResponseWriter, r *http.Request) {
	var req PolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.CreateMessagePolicy(r.Context(), req.Policy)
	if err != nil {
		if errors.Is(err, mherrors.ErrInvalidInput) {
			if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "policy cannot be empty"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("create message policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusCreated, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// UpdateMessagePolicy updates a message policy.
func (h *DataHandler) UpdateMessagePolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	var req PolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.UpdateMessagePolicy(r.Context(), id, req.Policy)
	if err != nil {
		if errors.Is(err, mherrors.ErrNotFound) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		if errors.Is(err, mherrors.ErrInvalidInput) {
			if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "policy cannot be empty"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("update message policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// DeleteMessagePolicy deletes a message policy.
func (h *DataHandler) DeleteMessagePolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	if err := h.policySvc.DeleteMessagePolicy(r.Context(), id); err != nil {
		if errors.Is(err, mherrors.ErrNotFound) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("delete message policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListConversationPolicies returns all conversation policies (with pagination).
func (h *DataHandler) ListConversationPolicies(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)
	offset := (page - 1) * perPage

	total, err := h.policySvc.CountConversationPolicies(r.Context())
	if err != nil {
		h.logger.Printf("count conversation policies error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	items, err := h.policySvc.GetAllConversationPolicies(r.Context(), perPage, offset)
	if err != nil {
		h.logger.Printf("list conversation policies error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := writeJSON(w, http.StatusOK, listResult{
		Items:      items,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: int(math.Ceil(float64(total) / float64(perPage))),
	}); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// GetConversationPolicy returns a single conversation policy by ID.
func (h *DataHandler) GetConversationPolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.GetConversationPolicy(r.Context(), id)
	if err != nil {
		if errors.Is(err, mherrors.ErrNotFound) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("get conversation policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// CreateConversationPolicy creates a new conversation policy.
func (h *DataHandler) CreateConversationPolicy(w http.ResponseWriter, r *http.Request) {
	var req PolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.CreateConversationPolicy(r.Context(), req.Policy)
	if err != nil {
		if errors.Is(err, mherrors.ErrInvalidInput) {
			if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "policy cannot be empty"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("create conversation policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusCreated, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// UpdateConversationPolicy updates a conversation policy.
func (h *DataHandler) UpdateConversationPolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	var req PolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.UpdateConversationPolicy(r.Context(), id, req.Policy)
	if err != nil {
		if errors.Is(err, mherrors.ErrNotFound) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		if errors.Is(err, mherrors.ErrInvalidInput) {
			if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "policy cannot be empty"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("update conversation policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// DeleteConversationPolicy deletes a conversation policy.
func (h *DataHandler) DeleteConversationPolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	if err := h.policySvc.DeleteConversationPolicy(r.Context(), id); err != nil {
		if errors.Is(err, mherrors.ErrNotFound) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("delete conversation policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
