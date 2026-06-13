package handlers

import (
	"encoding/json"
	"net/http"

	"docuai/backend/models"
	"docuai/backend/store"
)

type QuestionnaireHandler struct {
	store *store.Store
}

func NewQuestionnaireHandler(s *store.Store) *QuestionnaireHandler {
	return &QuestionnaireHandler{store: s}
}

func (h *QuestionnaireHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	var req models.QuestionnaireRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body", "INVALID_BODY")
		return
	}
	if req.SessionID == "" {
		writeError(w, http.StatusBadRequest, "session_id is required", "MISSING_SESSION")
		return
	}
	if len(req.Answers) == 0 {
		writeError(w, http.StatusBadRequest, "answers cannot be empty", "MISSING_ANSWERS")
		return
	}

	if err := h.store.SetQuestionnaire(r.Context(), req.SessionID, &req); err != nil {
		if err == store.ErrSessionNotFound {
			writeError(w, http.StatusNotFound, "session not found", "SESSION_NOT_FOUND")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not save questionnaire", "STORE_ERROR")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":     "answers saved",
		"session_id": req.SessionID,
	})
}
