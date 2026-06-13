package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"docuai/backend/models"
	"docuai/backend/store"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

const model = "gemini-2.5-flash"

type GeminiService struct {
	client *genai.Client
}

func NewGeminiService(apiKey string) (*GeminiService, error) {
	client, err := genai.NewClient(context.Background(), option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("creating gemini client: %w", err)
	}
	return &GeminiService{client: client}, nil
}

func (g *GeminiService) Close() { g.client.Close() }

// GenerateQuestions reads the document and produces a tailored questionnaire.
func (g *GeminiService) GenerateQuestions(ctx context.Context, docText string) (*models.GeneratedQuestions, error) {
	if len(docText) > 12000 {
		docText = docText[:12000] + "\n\n[Document truncated]"
	}

	prompt := fmt.Sprintf(`You are a contract analysis assistant. Read the contract below and generate 5 to 7 targeted questions to understand what the user cares about most — so you can later give them a personalised analysis.

CONTRACT:
---
%s
---

Generate questions that:
- Are specific to what is actually in THIS document (not generic)
- Help you understand the user's role, priorities, and concerns
- Cover the riskiest or most unusual clauses you spotted
- Mix question types: use radio for single choice, checkbox for multi-select, text for open answers

Return ONLY a valid JSON object in this exact shape — no markdown, no explanation:
{
  "questions": [
    {
      "id": "q1",
      "type": "radio",
      "text": "What is your role in this contract?",
      "options": ["Employee", "Contractor", "Employer", "Other"]
    },
    {
      "id": "q2",
      "type": "checkbox",
      "text": "Which of these concern you the most? (select all that apply)",
      "options": ["Option A", "Option B", "Option C"]
    },
    {
      "id": "q3",
      "type": "text",
      "text": "Is there anything specific you are worried about before signing?"
    }
  ]
}`, docText)

	raw, err := g.generate(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var q models.GeneratedQuestions
	if err := unmarshalJSON(raw, &q); err != nil {
		return nil, fmt.Errorf("parsing questions: %w", err)
	}
	if len(q.Questions) == 0 {
		return nil, fmt.Errorf("gemini returned no questions")
	}
	return &q, nil
}

// Analyse builds a personalised prompt from the doc + questionnaire answers and calls Gemini.
func (g *GeminiService) Analyse(ctx context.Context, sess *store.Session) (*models.AnalysisResult, error) {
	if sess.DocumentText == "" {
		return nil, store.ErrNoDocument
	}
	if sess.Questionnaire == nil {
		return nil, store.ErrNoQuestionnaire
	}

	docText := sess.DocumentText
	if len(docText) > 12000 {
		docText = docText[:12000] + "\n\n[Document truncated]"
	}

	// Build a readable answers block from question text + user answer.
	answerBlock := buildAnswerBlock(sess)

	prompt := fmt.Sprintf(`You are a contract analysis assistant helping a non-lawyer understand a legal document.

USER'S ANSWERS TO PERSONALISED QUESTIONS:
%s

CONTRACT:
---
%s
---

Based on the user's specific answers above, analyse the contract and return a JSON object in this exact shape:

{
  "summary": "<2-3 sentence plain-English overview of what this contract is and whether it is generally fair>",
  "clauses": [
    {
      "section": "<clause section number or name>",
      "title": "<short clause name>",
      "risk": "<high | review | clear>",
      "explanation": "<plain English explanation relevant to this specific user's situation, 2-4 sentences>",
      "suggestion": "<optional: what the user could negotiate or ask about, 1-2 sentences>"
    }
  ]
}

RULES:
- Only flag clauses that are relevant to what the user told you they care about.
- Risk: "high" = unfair or legally aggressive, "review" = worth understanding, "clear" = fair and standard.
- Write for someone with zero legal background.
- Return valid JSON only — no markdown, no code fences, no extra text.`,
		answerBlock, docText)

	raw, err := g.generate(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var result models.AnalysisResult
	if err := unmarshalJSON(raw, &result); err != nil {
		return nil, fmt.Errorf("parsing analysis: %w", err)
	}

	result.SessionID = sess.ID
	result.DocumentName = sess.DocumentName
	result.AnalysedAt = time.Now()
	return &result, nil
}

// buildAnswerBlock formats the Q&A pairs for the prompt.
// If we have the generated questions we use their text; otherwise fall back to IDs.
func buildAnswerBlock(sess *store.Session) string {
	var sb strings.Builder
	qMap := map[string]string{}
	if sess.GeneratedQuestions != nil {
		for _, q := range sess.GeneratedQuestions.Questions {
			qMap[q.ID] = q.Text
		}
	}
	for id, answer := range sess.Questionnaire.Answers {
		qText, ok := qMap[id]
		if !ok {
			qText = id
		}
		fmt.Fprintf(&sb, "Q: %s\nA: %s\n\n", qText, answer)
	}
	return sb.String()
}

func (g *GeminiService) generate(ctx context.Context, prompt string) (string, error) {
	m := g.client.GenerativeModel(model)
	m.SetTemperature(0.2)

	resp, err := m.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("gemini generate: %w", err)
	}

	var sb strings.Builder
	for _, cand := range resp.Candidates {
		if cand.Content == nil {
			continue
		}
		for _, part := range cand.Content.Parts {
			if t, ok := part.(genai.Text); ok {
				sb.WriteString(string(t))
			}
		}
	}
	return strings.TrimSpace(sb.String()), nil
}

func unmarshalJSON[T any](raw string, v *T) error {
	// Strip markdown fences if Gemini wraps despite being told not to.
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)
	if err := json.Unmarshal([]byte(raw), v); err != nil {
		return fmt.Errorf("json unmarshal: %w (raw: %.300s)", err, raw)
	}
	return nil
}
