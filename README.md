# ClauseIQ — Intelligent Contract Analysis

ClauseIQ helps you understand any contract before you sign it. Upload a document, answer a short AI-generated questionnaire tailored to what's actually in your contract, and get a plain-English breakdown of every clause that matters to your specific situation.

> Personal project · Not a legal service · Always consult a qualified lawyer before signing.

---

## What it does

1. **Upload** — Drop any PDF, Word doc, or plain-text contract
2. **AI Questionnaire** — Gemini reads your document and generates 5–7 targeted questions specific to the clauses it found (not a generic form)
3. **Personalised Analysis** — Based on your answers, Gemini flags clauses by risk level (High / Review / Clear) and explains each one in plain English

---

## Tech stack

| Layer | Technology |
|---|---|
| Frontend | React 18 + TypeScript + Vite |
| Backend | Go (net/http, no framework) |
| AI | Google Gemini 2.5 Flash |
| Database | MongoDB Atlas |
| Routing | React Router v6 |

---

## Project structure

```
ClauseIQ/
├── frontend/          # React + TypeScript (Vite)
│   └── src/
│       ├── api/       # Typed API client
│       ├── pages/     # LandingPage, AnalysePage
│       └── styles/    # Per-page CSS
└── backend/           # Go HTTP server
    ├── config/        # Env config loader
    ├── db/            # MongoDB connection
    ├── handlers/      # HTTP handlers (upload, questions, questionnaire, analyse)
    ├── middleware/     # CORS, request logger
    ├── models/        # Shared request/response types
    ├── services/      # Gemini AI client + document text extractor
    └── store/         # MongoDB session store with TTL
```

---

## API

| Method | Path | Description |
|---|---|---|
| GET | `/api/health` | Health check |
| POST | `/api/upload` | Upload contract (multipart) → returns `session_id` |
| POST | `/api/questions?session_id=` | Gemini generates tailored questions for this document |
| POST | `/api/questionnaire` | Save user's answers |
| POST | `/api/analyse` | Run full AI analysis → returns flagged clauses |

---

## Running locally

**Backend**
```bash
cd backend
cp .env.example .env   # add your GEMINI_API_KEY and MONGO_URI
go run .
# runs on :8080
```

**Frontend**
```bash
cd frontend
npm install
npm run dev
# runs on :5173
```

---

## Environment variables

```env
GEMINI_API_KEY=your_key_here
MONGO_URI=mongodb+srv://...
MONGO_DB=ClauseIQ
PORT=8080
ENV=development
```

---

## Clause types detected

- Non-Compete scope and duration
- IP & ownership assignment (including after-hours work)
- Termination notice periods and grounds
- Payment terms and kill fees
- Confidentiality / NDA breadth
- Arbitration and jury trial waivers
- Auto-renewal traps
- Liability caps and indemnification
