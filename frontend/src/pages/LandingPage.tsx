import { useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { uploadDocument } from '../api/client'
import '../styles/landing.css'

export default function LandingPage() {
  const navigate = useNavigate()
  const inputRef = useRef<HTMLInputElement>(null)
  const [dragging, setDragging] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [error, setError] = useState('')

  async function handleFile(file: File) {
    setError('')
    setUploading(true)
    try {
      const res = await uploadDocument(file)
      navigate(`/analyse/${res.session_id}`, {
        state: { documentName: res.document_name, wordCount: res.word_count },
      })
    } catch (e: any) {
      setError(e.message ?? 'Upload failed. Please try again.')
      setUploading(false)
    }
  }

  function onInputChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    if (file) handleFile(file)
  }

  function onDrop(e: React.DragEvent) {
    e.preventDefault()
    setDragging(false)
    const file = e.dataTransfer.files?.[0]
    if (file) handleFile(file)
  }

  return (
    <div className="page">
      {/* Nav */}
      <header className="nav">
        <div className="nav-inner">
          <div className="logo">
            <span className="logo-icon">⚖️</span>
            <span className="logo-text">ClauseIQ</span>
          </div>
          <nav className="nav-links">
            <a href="#how">How it works</a>
            <a href="#what">What it checks</a>
            <a href="#upload-section" className="nav-cta">Try it</a>
          </nav>
        </div>
      </header>

      {/* Hero */}
      <section className="hero">
        <div className="hero-inner">
          <span className="pill">Open-source project · Built by a developer</span>
          <h1>
            Understand any contract<br />
            <span className="accent">before you sign it.</span>
          </h1>
          <p className="hero-sub">
            Upload your contract, answer a few quick questions about what matters to
            you, and ClauseIQ tells you exactly which clauses to review — in plain English.
          </p>

          {/* Upload */}
          <div
            id="upload-section"
            className={`upload-box ${dragging ? 'dragging' : ''} ${uploading ? 'uploading' : ''}`}
            onDragOver={(e) => { e.preventDefault(); setDragging(true) }}
            onDragLeave={() => setDragging(false)}
            onDrop={onDrop}
            onClick={() => !uploading && inputRef.current?.click()}
          >
            <input
              ref={inputRef}
              type="file"
              accept=".pdf,.doc,.docx,.txt"
              style={{ display: 'none' }}
              onChange={onInputChange}
            />
            {uploading ? (
              <>
                <div className="spinner" />
                <p className="upload-label">Uploading your document…</p>
                <p className="upload-sub">This only takes a second</p>
              </>
            ) : (
              <>
                <div className="upload-icon">📄</div>
                <p className="upload-label">
                  {dragging ? 'Drop it here' : 'Drop your contract here'}
                </p>
                <p className="upload-sub">PDF, Word, or plain text · Up to 10 MB</p>
                <button className="btn-upload" type="button">Choose File</button>
              </>
            )}
          </div>

          {error && <p className="upload-error">{error}</p>}
          <p className="hero-note">No account needed · Your document is never stored beyond your session</p>
        </div>
      </section>

      {/* How it works */}
      <section className="how" id="how">
        <div className="section-inner">
          <h2>How it works</h2>
          <p className="section-sub">Three steps from document to clarity.</p>
          <div className="steps">
            <div className="step">
              <div className="step-num">1</div>
              <div className="step-body">
                <h3>Upload your contract</h3>
                <p>Drop any PDF, Word document, or plain-text file. ClauseIQ reads every clause — NDAs, employment agreements, lease contracts, freelance agreements, and more.</p>
              </div>
            </div>
            <div className="step-divider">↓</div>
            <div className="step">
              <div className="step-num">2</div>
              <div className="step-body">
                <h3>Answer a short questionnaire</h3>
                <p>We ask what role you're signing as and what you care about most — IP ownership, non-competes, payment terms, exit clauses. This shapes what we highlight for <em>you</em>.</p>
              </div>
            </div>
            <div className="step-divider">↓</div>
            <div className="step">
              <div className="step-num">3</div>
              <div className="step-body">
                <h3>Get a personalised review</h3>
                <p>ClauseIQ surfaces only the clauses relevant to your situation, labels them by risk level, and explains each one in plain language — no legal jargon.</p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* What it checks */}
      <section className="what" id="what">
        <div className="section-inner">
          <h2>What it checks</h2>
          <p className="section-sub">The clause types that carry the most risk for most people.</p>
          <div className="checks-grid">
            {[
              { icon: '🔒', title: 'Non-Compete', desc: 'Duration, geography, and scope — does this prevent you from working in your field?' },
              { icon: '💡', title: 'IP & Ownership', desc: 'Who owns work you create? Does it extend to personal projects outside work hours?' },
              { icon: '📅', title: 'Termination Terms', desc: 'Notice periods, grounds for dismissal, and what happens to unpaid work on exit.' },
              { icon: '🤝', title: 'Payment & Deliverables', desc: 'Late payment clauses, revision limits, kill fees, and scope creep traps.' },
              { icon: '🤐', title: 'Confidentiality / NDA', desc: 'How broad is "confidential"? Does it survive termination?' },
              { icon: '⚖️', title: 'Dispute Resolution', desc: 'Arbitration clauses that waive jury trial rights, jurisdiction lock-ins.' },
              { icon: '🔄', title: 'Auto-Renewal', desc: 'Contracts that renew silently and lock you in without notice.' },
              { icon: '📋', title: 'Liability Caps', desc: 'Indemnification obligations and limits on what you can claim if things go wrong.' },
            ].map((c) => (
              <div key={c.title} className="check-card">
                <span className="check-icon">{c.icon}</span>
                <div>
                  <strong>{c.title}</strong>
                  <p>{c.desc}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="footer">
        <div className="footer-inner">
          <div className="footer-brand"><span>⚖️</span><strong>ClauseIQ</strong></div>
          <p>A personal project — not a legal service. Always consult a qualified lawyer before making decisions based on a contract.</p>
          <p className="footer-credit">Built by a developer · Not affiliated with any law firm</p>
        </div>
      </footer>
    </div>
  )
}
