package handlers

import (
	"net/http"

	"docuai/backend/services"
	"docuai/backend/store"
)

type QuestionsHandler struct {
	store  *store.Store
	gemini *services.GeminiService
}

func NewQuestionsHandler(s *store.Store, g *services.GeminiService) *QuestionsHandler {
	return &QuestionsHandler{store: s, gemini: g}
}

// Handle POST /api/questions — reads the document and returns AI-generated questions.
func (h *QuestionsHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "session_id query param is required", "MISSING_SESSION")
		return
	}

	sess, err := h.store.Get(r.Context(), sessionID)
	if err != nil {
		if err == store.ErrSessionNotFound {
			writeError(w, http.StatusNotFound, "session not found", "SESSION_NOT_FOUND")
			return
		}
		writeError(w, http.StatusInternalServerError, "store error", "STORE_ERROR")
		return
	}

	// Return cached questions if already generated for this session.
	if sess.GeneratedQuestions != nil {
		writeJSON(w, http.StatusOK, sess.GeneratedQuestions)
		return
	}

	questions, err := h.gemini.GenerateQuestions(r.Context(), sess.DocumentText)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate questions: "+err.Error(), "GENERATION_ERROR")
		return
	}

	_ = h.store.SetGeneratedQuestions(r.Context(), sessionID, questions)
	writeJSON(w, http.StatusOK, questions)
}
