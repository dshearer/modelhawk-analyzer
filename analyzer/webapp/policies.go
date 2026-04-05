package webapp

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
)

// PolicyRequest is the request payload for creating/updating policies
type PolicyRequest struct {
	Policy string `json:"policy"`
}

// ListMessagePolicies returns all message policies (with pagination).
func (h *DataHandler) ListMessagePolicies(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)
	offset := (page - 1) * perPage

	total, err := models.MessagePolicies().Count(r.Context(), h.db)
	if err != nil {
		h.logger.Printf("count message policies error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	items, err := models.MessagePolicies(
		qm.OrderBy(models.MessagePolicyColumns.UpdatedAt+" DESC"),
		qm.Limit(perPage),
		qm.Offset(offset),
	).All(r.Context(), h.db)
	if err != nil {
		h.logger.Printf("list message policies error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = models.MessagePolicySlice{}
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

	policy, err := models.FindMessagePolicy(r.Context(), h.db, id)
	if err != nil {
		if errors.Is(err, errors.New("no rows in result set")) {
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

	policy := &models.MessagePolicy{
		Policy:    req.Policy,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := policy.Insert(r.Context(), h.db, boil.Infer()); err != nil {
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

	policy, err := models.FindMessagePolicy(r.Context(), h.db, id)
	if err != nil {
		if errors.Is(err, errors.New("no rows in result set")) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("find message policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	policy.Policy = req.Policy
	policy.UpdatedAt = time.Now()

	if _, err := policy.Update(r.Context(), h.db, boil.Infer()); err != nil {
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

	policy, err := models.FindMessagePolicy(r.Context(), h.db, id)
	if err != nil {
		if errors.Is(err, errors.New("no rows in result set")) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("find message policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if _, err := policy.Delete(r.Context(), h.db); err != nil {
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

	total, err := models.ConversationPolicies().Count(r.Context(), h.db)
	if err != nil {
		h.logger.Printf("count conversation policies error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	items, err := models.ConversationPolicies(
		qm.OrderBy(models.ConversationPolicyColumns.UpdatedAt+" DESC"),
		qm.Limit(perPage),
		qm.Offset(offset),
	).All(r.Context(), h.db)
	if err != nil {
		h.logger.Printf("list conversation policies error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = models.ConversationPolicySlice{}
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

	policy, err := models.FindConversationPolicy(r.Context(), h.db, id)
	if err != nil {
		if errors.Is(err, errors.New("no rows in result set")) {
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

	policy := &models.ConversationPolicy{
		Policy:    req.Policy,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := policy.Insert(r.Context(), h.db, boil.Infer()); err != nil {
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

	policy, err := models.FindConversationPolicy(r.Context(), h.db, id)
	if err != nil {
		if errors.Is(err, errors.New("no rows in result set")) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("find conversation policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	policy.Policy = req.Policy
	policy.UpdatedAt = time.Now()

	if _, err := policy.Update(r.Context(), h.db, boil.Infer()); err != nil {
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

	policy, err := models.FindConversationPolicy(r.Context(), h.db, id)
	if err != nil {
		if errors.Is(err, errors.New("no rows in result set")) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("find conversation policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if _, err := policy.Delete(r.Context(), h.db); err != nil {
		h.logger.Printf("delete conversation policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
