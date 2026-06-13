import { useEffect, useState } from 'react'
import { useParams, useLocation, useNavigate } from 'react-router-dom'
import {
  generateQuestions,
  submitQuestionnaire,
  runAnalysis,
  type Question,
  type AnalysisResult,
  type ClauseResult,
} from '../api/client'
import '../styles/analyse.css'

type Step = 'generating' | 'questionnaire' | 'analysing' | 'results'

const GENERATING_MESSAGES = [
  'Reading your document...',
  'Identifying key clauses...',
  'Building your questionnaire...',
]

const ANALYSING_MESSAGES = [
  'Reading every clause...',
  'Mapping against your concerns...',
  'Scoring risk levels...',
  'Writing plain-English explanations...',
  'Almost ready...',
]

export default function AnalysePage() {
  const { sessionId } = useParams<{ sessionId: string }>()
  const location = useLocation()
  const navigate = useNavigate()
  const docName: string = location.state?.documentName ?? 'Your Document'
  const wordCount: number = location.state?.wordCount ?? 0

  const [step, setStep] = useState<Step>('generating')
  const [loadingMsg, setLoadingMsg] = useState(GENERATING_MESSAGES[0])
  const [questions, setQuestions] = useState<Question[]>([])
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [result, setResult] = useState<AnalysisResult | null>(null)
  const [error, setError] = useState('')

  // On mount: call Gemini to generate questions for this document
  useEffect(() => {
    if (!sessionId) return

    let msgIdx = 0
    const interval = setInterval(() => {
      msgIdx = (msgIdx + 1) % GENERATING_MESSAGES.length
      setLoadingMsg(GENERATING_MESSAGES[msgIdx])
    }, 1800)

    generateQuestions(sessionId)
      .then((data) => {
        setQuestions(data.questions)
        setStep('questionnaire')
      })
      .catch((e) => {
        setError(e.message ?? 'Failed to generate questions.')
        setStep('questionnaire') // still show form, but empty
      })
      .finally(() => clearInterval(interval))
  }, [sessionId])

  function setAnswer(id: string, value: string) {
    setAnswers((prev) => ({ ...prev, [id]: value }))
  }

  function toggleCheckbox(id: string, option: string) {
    setAnswers((prev) => {
      const current = prev[id] ? prev[id].split(', ').filter(Boolean) : []
      const updated = current.includes(option)
        ? current.filter((o) => o !== option)
        : [...current, option]
      return { ...prev, [id]: updated.join(', ') }
    })
  }

  // Check that every question has at least some answer
  const allAnswered = questions.length > 0 && questions.every((q) => {
    const a = answers[q.id]
    return a && a.trim().length > 0
  })

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!allAnswered) return

    setStep('analysing')
    setError('')
    setLoadingMsg(ANALYSING_MESSAGES[0])

    let msgIdx = 0
    const interval = setInterval(() => {
      msgIdx = (msgIdx + 1) % ANALYSING_MESSAGES.length
      setLoadingMsg(ANALYSING_MESSAGES[msgIdx])
    }, 2200)

    try {
      await submitQuestionnaire({ session_id: sessionId!, answers })
      const analysis = await runAnalysis(sessionId!)
      setResult(analysis)
      setStep('results')
    } catch (e: any) {
      setError(e.message ?? 'Something went wrong. Please try again.')
      setStep('questionnaire')
    } finally {
      clearInterval(interval)
    }
  }

  return (
    <div className="analyse-page">
      <header className="analyse-nav">
        <button className="back-btn" onClick={() => navigate('/')}>
          &larr; Back
        </button>
        <div className="analyse-logo">
          <span>&#9878;&#65039;</span>
          <strong>ClauseIQ</strong>
        </div>
        <div className="doc-pill">
          <span className="doc-icon">&#128196;</span>
          <span className="doc-name">{docName}</span>
          {wordCount > 0 && <span className="doc-words">{wordCount.toLocaleString()} words</span>}
        </div>
      </header>

      <main className="analyse-main">

        {/* Generating questions */}
        {step === 'generating' && (
          <div className="loading-container">
            <div className="loading-ring" />
            <h2>{loadingMsg}</h2>
            <p>Gemini is reading your document to build a personalised questionnaire.</p>
          </div>
        )}

        {/* Questionnaire */}
        {step === 'questionnaire' && (
          <div className="q-container">
            <div className="q-header">
              <div className="q-header-badge">Personalised for your document</div>
              <h1>A few questions about your situation</h1>
              <p>
                These questions were generated based on what is actually in your contract.
                Your answers shape the analysis so you only see what is relevant to you.
              </p>
            </div>

            {error && <div className="error-banner">{error}</div>}

            {questions.length === 0 && !error && (
              <div className="error-banner">Could not load questions. Please go back and try again.</div>
            )}

            {questions.length > 0 && (
              <form className="q-form" onSubmit={handleSubmit}>
                {questions.map((q, idx) => (
                  <div key={q.id} className="q-field">
                    <p className="q-text">
                      <span className="q-index">{idx + 1}</span>
                      {q.text}
                    </p>

                    {q.type === 'radio' && q.options && (
                      <div className="radio-grid">
                        {q.options.map((opt) => (
                          <label
                            key={opt}
                            className={`radio-card ${answers[q.id] === opt ? 'selected' : ''}`}
                          >
                            <input
                              type="radio"
                              name={q.id}
                              value={opt}
                              checked={answers[q.id] === opt}
                              onChange={() => setAnswer(q.id, opt)}
                            />
                            {opt}
                          </label>
                        ))}
                      </div>
                    )}

                    {q.type === 'checkbox' && q.options && (
                      <div className="checkbox-grid">
                        {q.options.map((opt) => {
                          const selected = answers[q.id]?.split(', ').includes(opt) ?? false
                          return (
                            <label
                              key={opt}
                              className={`checkbox-card ${selected ? 'selected' : ''}`}
                            >
                              <input
                                type="checkbox"
                                checked={selected}
                                onChange={() => toggleCheckbox(q.id, opt)}
                              />
                              {opt}
                            </label>
                          )
                        })}
                      </div>
                    )}

                    {q.type === 'text' && (
                      <textarea
                        className="text-input"
                        rows={3}
                        placeholder="Type your answer here..."
                        value={answers[q.id] ?? ''}
                        onChange={(e) => setAnswer(q.id, e.target.value)}
                      />
                    )}
                  </div>
                ))}

                <button
                  type="submit"
                  className="btn-analyse"
                  disabled={!allAnswered}
                >
                  Analyse My Contract &rarr;
                </button>

                {!allAnswered && (
                  <p className="q-hint">Answer all questions above to continue.</p>
                )}
              </form>
            )}
          </div>
        )}

        {/* Analysing */}
        {step === 'analysing' && (
          <div className="loading-container">
            <div className="loading-ring" />
            <h2>{loadingMsg}</h2>
            <p>Gemini AI is building your personalised contract review based on your answers.</p>
          </div>
        )}

        {/* Results */}
        {step === 'results' && result && (
          <div className="results-container">
            <div className="results-header">
              <div>
                <h1>Your Contract Review</h1>
                <p className="results-meta">
                  {result.document_name} &nbsp;|&nbsp;
                  {result.clauses.length} clause{result.clauses.length !== 1 ? 's' : ''} flagged &nbsp;|&nbsp;
                  {new Date(result.analysed_at).toLocaleTimeString()}
                </p>
              </div>
              <button className="btn-new" onClick={() => navigate('/')}>
                Analyse Another
              </button>
            </div>

            <div className="risk-summary">
              {(['high', 'review', 'clear'] as const).map((r) => {
                const count = result.clauses.filter((c) => c.risk === r).length
                return (
                  <div key={r} className={`risk-count risk-count-${r}`}>
                    <span className="risk-num">{count}</span>
                    <span className="risk-lbl">
                      {r === 'high' ? 'High Risk' : r === 'review' ? 'Review' : 'Clear'}
                    </span>
                  </div>
                )
              })}
            </div>

            <div className="summary-card">
              <div className="summary-label">Overview</div>
              <p>{result.summary}</p>
            </div>

            <div className="clauses-list">
              {result.clauses.map((clause, i) => (
                <ClauseCard key={i} clause={clause} />
              ))}
            </div>

            <div className="results-footer">
              <p>&#9888;&#65039; This is an AI-generated review for educational purposes only. Always consult a qualified lawyer before signing.</p>
            </div>
          </div>
        )}

      </main>
    </div>
  )
}

function ClauseCard({ clause }: { clause: ClauseResult }) {
  const [open, setOpen] = useState(true)
  const riskLabel = clause.risk === 'high' ? 'High Risk' : clause.risk === 'review' ? 'Review' : 'Clear'

  return (
    <div className={`clause-card clause-${clause.risk}`}>
      <button className="clause-header" onClick={() => setOpen((o) => !o)}>
        <div className="clause-left">
          <span className={`risk-badge badge-${clause.risk}`}>{riskLabel}</span>
          <div>
            <span className="clause-title">{clause.title}</span>
            <span className="clause-section">{clause.section}</span>
          </div>
        </div>
        <span className="clause-chevron">{open ? '^' : 'v'}</span>
      </button>

      {open && (
        <div className="clause-body">
          <p className="clause-explanation">{clause.explanation}</p>
          {clause.suggestion && (
            <div className="clause-suggestion">
              <strong>What to do</strong>
              <p>{clause.suggestion}</p>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
