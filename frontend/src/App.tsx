import { BrowserRouter, Routes, Route } from 'react-router-dom'
import LandingPage from './pages/LandingPage'
import AnalysePage from './pages/AnalysePage'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/analyse/:sessionId" element={<AnalysePage />} />
      </Routes>
    </BrowserRouter>
  )
}
