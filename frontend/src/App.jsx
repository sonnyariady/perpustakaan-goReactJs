import { useState } from 'react'
import Dashboard from './components/Dashboard.jsx'
import Categories from './components/Categories.jsx'
import Books from './components/Books.jsx'
import Borrowers from './components/Borrowers.jsx'
import Loans from './components/Loans.jsx'

const NAV = [
  { id: 'dashboard', label: 'Dashboard', icon: '📊' },
  { id: 'categories', label: 'Kategori Buku', icon: '🗂️' },
  { id: 'books', label: 'Buku', icon: '📚' },
  { id: 'borrowers', label: 'Peminjam', icon: '👥' },
  { id: 'loans', label: 'Peminjaman', icon: '🔁' },
]

export default function App() {
  const [tab, setTab] = useState('dashboard')

  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">
          <span className="brand-icon">📖</span>
          <div>
            <div className="brand-title">Perpustakaan</div>
            <div className="brand-sub">Sistem Peminjaman Buku</div>
          </div>
        </div>
        <nav className="nav">
          {NAV.map((item) => (
            <button
              key={item.id}
              className={`nav-item ${tab === item.id ? 'active' : ''}`}
              onClick={() => setTab(item.id)}
            >
              <span className="nav-icon">{item.icon}</span>
              {item.label}
            </button>
          ))}
        </nav>
        <div className="sidebar-foot">Backend: Golang · Frontend: React</div>
      </aside>

      <main className="main">
        {tab === 'dashboard' && <Dashboard onNavigate={setTab} />}
        {tab === 'categories' && <Categories />}
        {tab === 'books' && <Books />}
        {tab === 'borrowers' && <Borrowers />}
        {tab === 'loans' && <Loans />}
      </main>
    </div>
  )
}
