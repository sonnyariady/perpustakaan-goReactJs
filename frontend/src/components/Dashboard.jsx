import { useEffect, useState } from 'react'
import { api } from '../api.js'
import { formatDate } from '../utils.js'

const CARDS = [
  { key: 'totalCategories', label: 'Kategori Buku', icon: '🗂️', color: 'blue' },
  { key: 'totalBooks', label: 'Judul Buku', icon: '📚', color: 'green' },
  { key: 'totalStock', label: 'Total Stok', icon: '🗃️', color: 'purple' },
  { key: 'totalBorrowers', label: 'Peminjam', icon: '👥', color: 'orange' },
  { key: 'activeLoans', label: 'Peminjaman Aktif', icon: '🕐', color: 'red' },
  { key: 'booksOut', label: 'Eksemplar Dipinjam', icon: '📤', color: 'teal' },
]

export default function Dashboard({ onNavigate }) {
  const [stats, setStats] = useState(null)
  const [loans, setLoans] = useState([])
  const [error, setError] = useState('')

  useEffect(() => {
    api.stats().then(setStats).catch((e) => setError(e.message))
    api.loans().then(setLoans).catch((e) => setError(e.message))
  }, [])

  if (error) return <div className="alert alert-error">{error}</div>
  if (!stats) return <div className="loading">Memuat…</div>

  const recent = loans.slice(0, 6)

  return (
    <div>
      <header className="page-head">
        <h2>Dashboard</h2>
        <p>Ringkasan aktivitas perpustakaan: jenis buku, stok, dan peminjaman.</p>
      </header>

      <div className="stats-grid">
        {CARDS.map((c) => (
          <div key={c.key} className={`stat-card stat-${c.color}`}>
            <div className="stat-icon">{c.icon}</div>
            <div>
              <div className="stat-value">{stats[c.key]}</div>
              <div className="stat-label">{c.label}</div>
            </div>
          </div>
        ))}
      </div>

      <div className="two-col">
        <section className="panel">
          <div className="panel-head">
            <h3>Buku Paling Sering Dipinjam</h3>
          </div>
          {stats.popularBooks.length === 0 ? (
            <p className="muted">Belum ada data peminjaman.</p>
          ) : (
            <table className="table">
              <thead>
                <tr>
                  <th>#</th>
                  <th>Judul</th>
                  <th className="num">Total Dipinjam</th>
                </tr>
              </thead>
              <tbody>
                {stats.popularBooks.map((b, i) => (
                  <tr key={b.bookId}>
                    <td className="muted">{i + 1}</td>
                    <td>{b.title}</td>
                    <td className="num">
                      <span className="badge badge-blue">{b.count}×</span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>

        <section className="panel">
          <div className="panel-head">
            <h3>Peminjaman Terbaru</h3>
            <button className="btn btn-ghost" onClick={() => onNavigate('loans')}>
              Lihat semua →
            </button>
          </div>
          {recent.length === 0 ? (
            <p className="muted">Belum ada peminjaman.</p>
          ) : (
            <table className="table">
              <thead>
                <tr>
                  <th>Buku</th>
                  <th>Peminjam</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {recent.map((l) => (
                  <tr key={l.id}>
                    <td>
                      {l.bookTitle}
                      <div className="sub">{formatDate(l.borrowedAt)}</div>
                    </td>
                    <td>{l.borrower}</td>
                    <td>
                      {l.status === 'dipinjam' ? (
                        <span className="badge badge-red">Dipinjam</span>
                      ) : (
                        <span className="badge badge-green">Dikembalikan</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
      </div>
    </div>
  )
}
