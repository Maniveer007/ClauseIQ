package handlers

import (
	"net/http"
	"strings"

	"docuai/backend/models"
	"docuai/backend/services"
	"docuai/backend/store"

	"github.com/google/uuid"
)

const maxUploadSize = 10 * 1024 * 1024 // 10 MB

type UploadHandler struct {
	store *store.Store
}

func NewUploadHandler(s *store.Store) *UploadHandler {
	return &UploadHandler{store: s}
}

func (h *UploadHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeError(w, http.StatusBadRequest, "file too large or invalid form", "INVALID_FORM")
		return
	}

	file, header, err := r.FormFile("document")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing 'document' field in form", "MISSING_FILE")
		return
	}
	defer file.Close()

	text, err := services.ExtractText(header.Filename, file)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error(), "EXTRACTION_FAILED")
		return
	}

	wordCount := len(strings.Fields(text))
	sessionID := uuid.NewString()

	if err := h.store.Create(r.Context(), sessionID, header.Filename, text, wordCount); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save session", "STORE_ERROR")
		return
	}

	writeJSON(w, http.StatusCreated, models.UploadResponse{
		SessionID:    sessionID,
		DocumentName: header.Filename,
		WordCount:    wordCount,
	})
}
