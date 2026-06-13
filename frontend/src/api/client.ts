const BASE = 'http://localhost:8080'

export interface UploadResponse {
  session_id: string
  document_name: string
  word_count: number
}

export interface Question {
  id: string
  type: 'radio' | 'checkbox' | 'text'
  text: string
  options?: string[]
}

export interface GeneratedQuestions {
  questions: Question[]
}

export interface QuestionnairePayload {
  session_id: string
  answers: Record<string, string>
}

export interface ClauseResult {
  section: string
  title: string
  risk: 'high' | 'review' | 'clear'
  explanation: string
  suggestion?: string
}

export interface AnalysisResult {
  session_id: string
  document_name: string
  summary: string
  clauses: ClauseResult[]
  analysed_at: string
}

async function request<T>(path: string, options: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, options)
  const data = await res.json()
  if (!res.ok) throw new Error(data.error ?? 'Request failed')
  return data as T
}

export async function uploadDocument(file: File): Promise<UploadResponse> {
  const form = new FormData()
  form.append('document', file)
  return request<UploadResponse>('/api/upload', { method: 'POST', body: form })
}

export async function generateQuestions(sessionId: string): Promise<GeneratedQuestions> {
  return request<GeneratedQuestions>(`/api/questions?session_id=${sessionId}`, { method: 'POST' })
}

export async function submitQuestionnaire(payload: QuestionnairePayload): Promise<void> {
  await request('/api/questionnaire', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
}

export async function runAnalysis(sessionId: string): Promise<AnalysisResult> {
  return request<AnalysisResult>('/api/analyse', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ session_id: sessionId }),
  })
}
