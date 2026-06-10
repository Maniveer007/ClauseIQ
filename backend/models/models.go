package models

import "time"

// ── Upload ──────────────────────────────────────────────────────────────────

type UploadResponse struct {
	SessionID    string `json:"session_id"`
	DocumentName string `json:"document_name"`
	WordCount    int    `json:"word_count"`
}

// ── AI-generated questionnaire ───────────────────────────────────────────────

// Question is one AI-generated question about the uploaded document.
type Question struct {
	ID       string   `json:"id"                 bson:"id"`
	Type     string   `json:"type"               bson:"type"`    // "radio" | "checkbox" | "text"
	Text     string   `json:"text"               bson:"text"`
	Options  []string `json:"options,omitempty"  bson:"options,omitempty"`
}

// GeneratedQuestions is the full questionnaire Gemini creates per document.
type GeneratedQuestions struct {
	Questions []Question `json:"questions"`
}

// ── Questionnaire answers ────────────────────────────────────────────────────

// QuestionnaireRequest carries the user's answers keyed by question ID.
type QuestionnaireRequest struct {
	SessionID string            `json:"session_id"`
	Answers   map[string]string `json:"answers"` // q_id -> answer text (checkboxes joined with ", ")
}

// ── Analysis request / result ────────────────────────────────────────────────

type AnalyseRequest struct {
	SessionID string `json:"session_id"`
}

type ClauseResult struct {
	Section     string `json:"section"              bson:"section"`
	Title       string `json:"title"                bson:"title"`
	Risk        string `json:"risk"                 bson:"risk"`        // high | review | clear
	Explanation string `json:"explanation"          bson:"explanation"`
	Suggestion  string `json:"suggestion,omitempty" bson:"suggestion,omitempty"`
}

type AnalysisResult struct {
	SessionID    string         `json:"session_id"   bson:"session_id"`
	DocumentName string         `json:"document_name" bson:"document_name"`
	Summary      string         `json:"summary"      bson:"summary"`
	Clauses      []ClauseResult `json:"clauses"      bson:"clauses"`
	AnalysedAt   time.Time      `json:"analysed_at"  bson:"analysed_at"`
}

// ── Error envelope ───────────────────────────────────────────────────────────

type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}
