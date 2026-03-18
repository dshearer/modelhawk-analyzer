package webapp

import (
	"database/sql"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/dylan/modelhawk-analyzer/models"
)

// DataHandler serves the REST API for browsing database content.
type DataHandler struct {
	db     *sql.DB
	logger *log.Logger
}

func NewDataHandler(db *sql.DB, logger *log.Logger) *DataHandler {
	return &DataHandler{db: db, logger: logger}
}

type listResult struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PerPage    int         `json:"per_page"`
	TotalPages int         `json:"total_pages"`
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
	mods = append(mods, qm.OrderBy("sent_at DESC"), qm.Limit(perPage), qm.Offset(offset))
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

	mods = append(mods, qm.OrderBy("called_at DESC"), qm.Limit(perPage), qm.Offset(offset))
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
		"SELECT DISTINCT app FROM responses UNION SELECT DISTINCT app FROM tool_calls ORDER BY app")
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
		"SELECT DISTINCT name FROM tool_calls ORDER BY name")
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

// Stats returns summary statistics.
func (h *DataHandler) Stats(w http.ResponseWriter, r *http.Request) {
	var responseCount, toolCallCount int64
	h.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM responses").Scan(&responseCount)
	h.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM tool_calls").Scan(&toolCallCount)

	var latestResponse, latestToolCall *time.Time
	var t sql.NullTime
	if err := h.db.QueryRowContext(r.Context(), "SELECT MAX(sent_at) FROM responses").Scan(&t); err == nil && t.Valid {
		latestResponse = &t.Time
	}
	if err := h.db.QueryRowContext(r.Context(), "SELECT MAX(called_at) FROM tool_calls").Scan(&t); err == nil && t.Valid {
		latestToolCall = &t.Time
	}

	if err := writeJSON(w, http.StatusOK, map[string]interface{}{
		"response_count":   responseCount,
		"tool_call_count":  toolCallCount,
		"latest_response":  latestResponse,
		"latest_tool_call": latestToolCall,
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
