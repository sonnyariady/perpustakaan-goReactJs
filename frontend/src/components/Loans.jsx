import { useEffect, useMemo, useState } from 'react'
import { api } from '../api.js'
import { formatDate, defaultDueDate } from '../utils.js'
import Alert from './Alert.jsx'

export default function Loans() {
  const [loans, setLoans] = useState([])
  const [books, setBooks] = useState([])
  const [borrowers, setBorrowers] = useState([])
  const [form, setForm] = useState({ bookId: '', borrowerId: '', quantity: 1, dueDate: defaultDueDate() })
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)

  const load = () =>
    Promise.all([api.loans(), api.books(), api.borrowers()])
      .then(([l, b, p]) => {
        setLoans(l)
        setBooks(b)
        setBorrowers(p)
      })
      .catch((e) => setError(e.message))

  useEffect(() => {
    load()
  }, [])

  const selected = useMemo(() => books.find((b) => b.id === form.bookId), [books, form.bookId])

  async function borrow(e) {
    e.preventDefault()
    setBusy(true)
    setError('')
    setNotice('')
    try {
      await api.createLoan({ ...form, dueDate: new Date(form.dueDate).toISOString() })
      setNotice('Buku berhasil dipinjam.')
      setForm({ bookId: '', borrowerId: '', quantity: 1, dueDate: defaultDueDate() })
      await load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function doReturn(l) {
    if (!window.confirm(`Kembalikan "${l.bookTitle}" (${l.quantity} eks.) oleh ${l.borrower}?`)) return
    setError('')
    setNotice('')
    try {
      await api.returnLoan(l.id)
      setNotice(`"${l.bookTitle}" telah dikembalikan.`)
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  async function remove(l) {
    if (!window.confirm(`Hapus catatan peminjaman "${l.bookTitle}"?`)) return
    setError('')
    setNotice('')
    try {
      await api.deleteLoan(l.id)
      setNotice('Catatan peminjaman dihapus.')
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  const active = loans.filter((l) => l.status === 'dipinjam')
  const returned = loans.filter((l) => l.status === 'dikembalikan')

  return (
    <div>
      <header className="page-head">
        <h2>Peminjaman Buku</h2>
        <p>Catat siapa yang meminjam buku apa, berapa banyak, dan kapan harus dikembalikan.</p>
      </header>

      <Alert kind="error" message={error} onDismiss={() => setError('')} />
      <Alert kind="success" message={notice} onDismiss={() => setNotice('')} />

      <section className="panel">
        <div className="panel-head">
          <h3>Form Peminjaman Baru</h3>
        </div>
        <form className="form-grid" onSubmit={borrow}>
          <label>
            Buku yang Dipinjam
            <select
              className="input"
              value={form.bookId}
              onChange={(e) => setForm({ ...form, bookId: e.target.value })}
              required
            >
              <option value="">— pilih buku —</option>
              {books.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.title} · {b.categoryName} (tersisa {b.available})
                </option>
              ))}
            </select>
          </label>
          <label>
            Peminjam
            <select
              className="input"
              value={form.borrowerId}
              onChange={(e) => setForm({ ...form, borrowerId: e.target.value })}
              required
            >
              <option value="">— pilih peminjam —</option>
              {borrowers.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            Jumlah Dipinjam
            <input
              className="input"
              type="number"
              min="1"
              max={selected ? selected.available : undefined}
              value={form.quantity}
              onChange={(e) => setForm({ ...form, quantity: Number(e.target.value) })}
              required
            />
          </label>
          <label>
            Tanggal Kembali
            <input
              className="input"
              type="date"
              value={form.dueDate.slice(0, 10)}
              onChange={(e) => setForm({ ...form, dueDate: new Date(e.target.value + 'T23:59:59').toISOString() })}
              required
            />
          </label>
          {selected && selected.available < form.quantity && (
            <div className="alert alert-error form-hint">
              Stok tersedia hanya {selected.available}, tidak cukup untuk {form.quantity}.
            </div>
          )}
          <div className="form-actions">
            <button className="btn btn-primary" disabled={busy || (selected && selected.available < form.quantity)}>
              📤 Pinjam Buku
            </button>
          </div>
        </form>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h3>Sedang Dipinjam ({active.length})</h3>
        </div>
        {active.length === 0 ? (
          <p className="muted">Tidak ada buku yang sedang dipinjam.</p>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>Buku</th>
                <th>Kategori</th>
                <th>Peminjam</th>
                <th className="num">Jumlah</th>
                <th>Dipinjam</th>
                <th>Jatuh Tempo</th>
                <th className="num">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {active.map((l) => {
                const overdue = new Date(l.dueDate) < new Date()
                return (
                  <tr key={l.id}>
                    <td>{l.bookTitle}</td>
                    <td>
                      <span className="badge badge-purple">{l.category}</span>
                    </td>
                    <td>{l.borrower}</td>
                    <td className="num">{l.quantity}</td>
                    <td>{formatDate(l.borrowedAt)}</td>
                    <td>
                      {formatDate(l.dueDate)}
                      {overdue && <span className="badge badge-red">Terlambat</span>}
                    </td>
                    <td className="num actions">
                      <button className="btn btn-success btn-sm" onClick={() => doReturn(l)}>
                        Kembalikan
                      </button>
                      <button className="btn btn-danger btn-sm" onClick={() => remove(l)}>
                        Hapus
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        )}
      </section>

      <section className="panel">
        <div className="panel-head">
          <h3>Riwayat Pengembalian ({returned.length})</h3>
        </div>
        {returned.length === 0 ? (
          <p className="muted">Belum ada riwayat pengembalian.</p>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>Buku</th>
                <th>Peminjam</th>
                <th className="num">Jumlah</th>
                <th>Dipinjam</th>
                <th>Dikembalikan</th>
                <th className="num">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {returned.map((l) => (
                <tr key={l.id}>
                  <td>{l.bookTitle}</td>
                  <td>{l.borrower}</td>
                  <td className="num">{l.quantity}</td>
                  <td>{formatDate(l.borrowedAt)}</td>
                  <td>{formatDate(l.returnedAt)}</td>
                  <td className="num actions">
                    <button className="btn btn-danger btn-sm" onClick={() => remove(l)}>
                      Hapus
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </div>
  )
}
