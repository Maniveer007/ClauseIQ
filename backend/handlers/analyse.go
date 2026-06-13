package handlers

import (
	"encoding/json"
	"net/http"

	"docuai/backend/models"
	"docuai/backend/services"
	"docuai/backend/store"
)

type AnalyseHandler struct {
	store  *store.Store
	gemini *services.GeminiService
}

func NewAnalyseHandler(s *store.Store, g *services.GeminiService) *AnalyseHandler {
	return &AnalyseHandler{store: s, gemini: g}
}

func (h *AnalyseHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	var req models.AnalyseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body", "INVALID_BODY")
		return
	}
	if req.SessionID == "" {
		writeError(w, http.StatusBadRequest, "session_id is required", "MISSING_SESSION")
		return
	}

	sess, err := h.store.Get(r.Context(), req.SessionID)
	if err != nil {
		if err == store.ErrSessionNotFound {
			writeError(w, http.StatusNotFound, "session not found", "SESSION_NOT_FOUND")
			return
		}
		writeError(w, http.StatusInternalServerError, "store error", "STORE_ERROR")
		return
	}

	if sess.Questionnaire == nil {
		writeError(w, http.StatusBadRequest, "complete the questionnaire before analysing", "NO_QUESTIONNAIRE")
		return
	}

	// Return cached result if Gemini already ran for this session.
	if sess.Result != nil {
		writeJSON(w, http.StatusOK, sess.Result)
		return
	}

	result, err := h.gemini.Analyse(r.Context(), sess)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "analysis failed: "+err.Error(), "ANALYSIS_ERROR")
		return
	}

	_ = h.store.SetResult(r.Context(), req.SessionID, result)
	writeJSON(w, http.StatusOK, result)
}
