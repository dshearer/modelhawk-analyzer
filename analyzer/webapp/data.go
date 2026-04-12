package webapp

import (
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/aarondl/sqlboiler/v4/types"
	"github.com/dylan/modelhawk-analyzer/analyzer/convs"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"github.com/dylan/modelhawk-analyzer/analyzer/policies"
	"github.com/dylan/modelhawk-analyzer/analyzer/workers"
	"github.com/riverqueue/river"
)

// DataHandler serves the REST API for browsing database content.
type DataHandler struct {
	db          *sql.DB
	logger      *log.Logger
	convSvc     *convs.Service
	policySvc   *policies.Service
	riverClient *river.Client[*sql.Tx]
}

func NewDataHandler(db *sql.DB, logger *log.Logger, riverClient *river.Client[*sql.Tx]) (*DataHandler, error) {
	return &DataHandler{
		db:          db,
		logger:      logger,
		convSvc:     convs.NewService(logger, db),
		policySvc:   policies.NewService(logger, db),
		riverClient: riverClient,
	}, nil
}

type listResult struct {
	Items      any   `json:"items"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalPages int   `json:"total_pages"`
}

// ListResponses returns a paginated, filterable list of responses.
func (h *DataHandler) ListResponses(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)
	offset := (page - 1) * perPage

	var mods []qm.QueryMod
	if app := r.URL.Query().Get("app"); app != "" {
		mods = append(mods, models.ResponseWhere.App.EQ(app))
	}
	if from := r.URL.Query().Get("from"); from != "" {
		if t, err := time.Parse(time.RFC3339, from); err == nil {
			mods = append(mods, models.ResponseWhere.SentAt.GTE(t))
		}
	}
	if to := r.URL.Query().Get("to"); to != "" {
		if t, err := time.Parse(time.RFC3339, to); err == nil {
			mods = append(mods, models.ResponseWhere.SentAt.LTE(t))
		}
	}

	// Count total
	countMods := make([]qm.QueryMod, len(mods))
	copy(countMods, mods)
	total, err := models.Responses(countMods...).Count(r.Context(), h.db)
	if err != nil {
		h.logger.Printf("count responses error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Fetch page
	mods = append(mods, qm.OrderBy(models.ResponseColumns.SentAt+" DESC"), qm.Limit(perPage), qm.Offset(offset))
	items, err := models.Responses(mods...).All(r.Context(), h.db)
	if err != nil {
		h.logger.Printf("list responses error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = models.ResponseSlice{}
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

// GetResponse returns a single response by ID.
func (h *DataHandler) GetResponse(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	resp, err := models.FindResponse(r.Context(), h.db, id)
	if err != nil {
		if err == sql.ErrNoRows {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("get response error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, resp); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// ListToolCalls returns a paginated, filterable list of tool calls.
func (h *DataHandler) ListToolCalls(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)
	offset := (page - 1) * perPage

	var mods []qm.QueryMod
	if app := r.URL.Query().Get("app"); app != "" {
		mods = append(mods, models.ToolCallWhere.App.EQ(app))
	}
	if name := r.URL.Query().Get("name"); name != "" {
		mods = append(mods, models.ToolCallWhere.Name.EQ(name))
	}
	if from := r.URL.Query().Get("from"); from != "" {
		if t, err := time.Parse(time.RFC3339, from); err == nil {
			mods = append(mods, models.ToolCallWhere.CalledAt.GTE(t))
		}
	}
	if to := r.URL.Query().Get("to"); to != "" {
		if t, err := time.Parse(time.RFC3339, to); err == nil {
			mods = append(mods, models.ToolCallWhere.CalledAt.LTE(t))
		}
	}

	countMods := make([]qm.QueryMod, len(mods))
	copy(countMods, mods)
	total, err := models.ToolCalls(countMods...).Count(r.Context(), h.db)
	if err != nil {
		h.logger.Printf("count tool calls error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	mods = append(mods, qm.OrderBy(models.ToolCallColumns.CalledAt+" DESC"), qm.Limit(perPage), qm.Offset(offset))
	items, err := models.ToolCalls(mods...).All(r.Context(), h.db)
	if err != nil {
		h.logger.Printf("list tool calls error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = models.ToolCallSlice{}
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

// GetToolCall returns a single tool call by ID.
func (h *DataHandler) GetToolCall(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	tc, err := models.FindToolCall(r.Context(), h.db, id)
	if err != nil {
		if err == sql.ErrNoRows {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("get tool call error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, tc); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// ListApps returns distinct app names.
func (h *DataHandler) ListApps(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(),
		"SELECT DISTINCT "+models.ResponseColumns.App+" FROM "+models.TableNames.Responses+
			" UNION SELECT DISTINCT "+models.ToolCallColumns.App+" FROM "+models.TableNames.ToolCalls+
			" ORDER BY "+models.ResponseColumns.App)
	if err != nil {
		h.logger.Printf("list apps error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var apps []string
	for rows.Next() {
		var app string
		if err := rows.Scan(&app); err != nil {
			h.logger.Printf("scan app error: %v", err)
			continue
		}
		apps = append(apps, app)
	}
	if apps == nil {
		apps = []string{}
	}
	if err := writeJSON(w, http.StatusOK, apps); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// ListToolNames returns distinct tool call names.
func (h *DataHandler) ListToolNames(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(),
		"SELECT DISTINCT "+models.ToolCallColumns.Name+" FROM "+models.TableNames.ToolCalls+
			" ORDER BY "+models.ToolCallColumns.Name)
	if err != nil {
		h.logger.Printf("list tool names error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			h.logger.Printf("scan name error: %v", err)
			continue
		}
		names = append(names, name)
	}
	if names == nil {
		names = []string{}
	}
	if err := writeJSON(w, http.StatusOK, names); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// ListViolationPolicyNames returns distinct policy names available in violations.
func (h *DataHandler) ListViolationPolicyNames(w http.ResponseWriter, r *http.Request) {
	names, err := h.policySvc.ListViolationPolicyNames(r.Context())
	if err != nil {
		h.logger.Printf("list violation policy names error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, names); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// ListConversations returns a paginated, filterable list of conversations.
func (h *DataHandler) ListConversations(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)

	items, total, err := h.convSvc.List(r.Context(), page, perPage)
	if err != nil {
		h.logger.Printf("list conversations error: %v", err)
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

func (h *DataHandler) GetConversation(w http.ResponseWriter, r *http.Request) {
	// parse args
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	// get conversation
	conv, messages, err := h.convSvc.GetFullConversation(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("get conversation error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// map msg IDs to hashes
	msgIDToHash := make(map[int][]byte)
	for _, m := range messages {
		msgIDToHash[m.ID] = m.Sha256
	}

	// reformat messages
	type messageJSON struct {
		Sha256       string     `json:"sha256"`
		App          string     `json:"app"`
		ParentSHA256 *string    `json:"parent_sha256,omitempty"`
		Content      types.JSON `json:"content"`
		SentAt       time.Time  `json:"sent_at"`
	}
	var messagesJSON []messageJSON
	for _, m := range messages {
		var parentSHA *string
		if m.ParentID.Valid {
			parentSHA = new(hex.EncodeToString(msgIDToHash[int(m.ParentID.Int)]))
		}
		messagesJSON = append(messagesJSON, messageJSON{
			Sha256:       hex.EncodeToString(m.Sha256),
			App:          m.App,
			ParentSHA256: parentSHA,
			Content:      m.Content,
			SentAt:       m.SentAt,
		})
	}

	// return response
	if err := writeJSON(w, http.StatusOK, map[string]any{
		"id":       conv.ID,
		"messages": messagesJSON,
	}); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// Stats returns summary statistics.
func (h *DataHandler) Stats(w http.ResponseWriter, r *http.Request) {
	var responseCount, toolCallCount, conversationCount int64
	h.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM "+models.TableNames.Responses).Scan(&responseCount)
	h.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM "+models.TableNames.ToolCalls).Scan(&toolCallCount)
	h.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM "+models.TableNames.Conversations).Scan(&conversationCount)

	var latestResponse, latestToolCall, latestConversation *time.Time
	var t sql.NullTime
	if err := h.db.QueryRowContext(r.Context(), "SELECT MAX("+models.ResponseColumns.SentAt+") FROM "+models.TableNames.Responses).Scan(&t); err == nil && t.Valid {
		latestResponse = &t.Time
	}
	if err := h.db.QueryRowContext(r.Context(), "SELECT MAX("+models.ToolCallColumns.CalledAt+") FROM "+models.TableNames.ToolCalls).Scan(&t); err == nil && t.Valid {
		latestToolCall = &t.Time
	}
	if err := h.db.QueryRowContext(r.Context(), "SELECT MAX("+models.ConversationColumns.UpdatedAt+") FROM "+models.TableNames.Conversations).Scan(&t); err == nil && t.Valid {
		latestConversation = &t.Time
	}

	if err := writeJSON(w, http.StatusOK, map[string]any{
		"response_count":      responseCount,
		"tool_call_count":     toolCallCount,
		"latest_response":     latestResponse,
		"latest_tool_call":    latestToolCall,
		"conversation_count":  conversationCount,
		"latest_conversation": latestConversation,
	}); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

type policyRequest struct {
	Name    string           `json:"name"`
	Content policies.Content `json:"content"`
}

// ListPolicies returns a paginated list of policies.
func (h *DataHandler) ListPolicies(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)

	items, total, err := h.policySvc.List(r.Context(), page, perPage)
	if err != nil {
		h.logger.Printf("list policies error: %v", err)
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

// GetPolicy returns a single policy by ID.
func (h *DataHandler) GetPolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.Get(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("get policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// CreatePolicy creates a new policy.
func (h *DataHandler) CreatePolicy(w http.ResponseWriter, r *http.Request) {
	var req policyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}
	if req.Name == "" {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.Create(r.Context(), req.Name, req.Content)
	if err != nil {
		h.logger.Printf("create policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusCreated, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// UpdatePolicy updates an existing policy.
func (h *DataHandler) UpdatePolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	var req policyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}
	if req.Name == "" {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policy, err := h.policySvc.Update(r.Context(), id, req.Name, req.Content)
	if err != nil {
		if err == sql.ErrNoRows {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("update policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := writeJSON(w, http.StatusOK, policy); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// DeletePolicy deletes a policy by ID.
func (h *DataHandler) DeletePolicy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	if err := h.policySvc.Delete(r.Context(), id); err != nil {
		if err == sql.ErrNoRows {
			if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		h.logger.Printf("delete policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseViolationType(v string) (string, bool) {
	if v == "" || v == "message" || v == "conversation" {
		return v, true
	}
	return "", false
}

func parseRuleIndex(v string) (int, bool) {
	if v == "" {
		return -1, true
	}
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed < 0 {
		return -1, false
	}
	return parsed, true
}

// ListViolations returns a paginated list of message and conversation rule violations.
func (h *DataHandler) ListViolations(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)

	violationType, ok := parseViolationType(r.URL.Query().Get("type"))
	if !ok {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid type"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	policyNames := r.URL.Query()["policy_name"]

	ruleIndex, ok := parseRuleIndex(r.URL.Query().Get("rule_index"))
	if !ok {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid rule_index"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	items, total, err := h.policySvc.ListViolations(r.Context(), page, perPage, policies.ViolationFilter{
		ViolationType: violationType,
		PolicyNames:   policyNames,
		RuleIndex:     ruleIndex,
	})
	if err != nil {
		h.logger.Printf("list violations error: %v", err)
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

func parsePagination(r *http.Request) (page, perPage int) {
	page = 1
	perPage = 50
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}
	if pp, err := strconv.Atoi(r.URL.Query().Get("per_page")); err == nil && pp > 0 && pp <= 100 {
		perPage = pp
	}
	return
}

// DeleteViolations deletes a batch of violations by type and ID.
func (h *DataHandler) DeleteViolations(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Violations []struct {
			Type string `json:"type"`
			ID   int    `json:"id"`
		} `json:"violations"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}
	if len(req.Violations) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	refs := make([]policies.ViolationRef, 0, len(req.Violations))
	for _, v := range req.Violations {
		if v.Type != "message" && v.Type != "conversation" {
			if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid violation type: " + v.Type}); err != nil {
				h.logger.Printf("write json error: %v", err)
			}
			return
		}
		refs = append(refs, policies.ViolationRef{Type: v.Type, ID: v.ID})
	}

	if err := h.policySvc.DeleteViolations(r.Context(), refs); err != nil {
		h.logger.Printf("delete violations error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *DataHandler) EnqueueBackfill(w http.ResponseWriter, r *http.Request) {
	policyID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	// freeze policy
	frozenPolicy, err := h.policySvc.FreezePolicy(r.Context(), policyID)
	if errors.Is(err, sql.ErrNoRows) {
		if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}
	if err != nil {
		h.logger.Printf("freeze policy error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// enqueue backfill job
	job := workers.BackfillArgs{FrozenPolicyID: frozenPolicy.ID}
	if _, err := h.riverClient.Insert(r.Context(), job, nil); err != nil {
		h.logger.Printf("enqueue backfill job error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.logger.Println("enqueued backfill job")

	w.WriteHeader(http.StatusNoContent)
}
