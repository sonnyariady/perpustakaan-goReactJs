import { useEffect, useState } from 'react'
import { api } from '../api.js'
import Alert from './Alert.jsx'
import Modal from './Modal.jsx'

const EMPTY = { name: '', email: '', phone: '' }

export default function Borrowers() {
  const [items, setItems] = useState([])
  const [editing, setEditing] = useState(null)
  const [form, setForm] = useState(EMPTY)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)

  const load = () => api.borrowers().then(setItems).catch((e) => setError(e.message))
  useEffect(() => {
    load()
  }, [])

  function openNew() {
    setForm(EMPTY)
    setEditing('new')
  }
  function openEdit(p) {
    setForm({ name: p.name, email: p.email, phone: p.phone })
    setEditing(p)
  }

  async function save(e) {
    e.preventDefault()
    setBusy(true)
    setError('')
    setNotice('')
    try {
      if (editing === 'new') {
        await api.createBorrower(form)
        setNotice('Peminjam berhasil ditambahkan.')
      } else {
        await api.updateBorrower(editing.id, form)
        setNotice('Data peminjam diperbarui.')
      }
      setEditing(null)
      await load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function remove(p) {
    if (!window.confirm(`Hapus peminjam "${p.name}"?`)) return
    setError('')
    setNotice('')
    try {
      await api.deleteBorrower(p.id)
      setNotice('Peminjam dihapus.')
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div>
      <header className="page-head">
        <h2>Peminjam</h2>
        <p>Siapa saja yang meminjam buku di perpustakaan.</p>
      </header>

      <Alert kind="error" message={error} onDismiss={() => setError('')} />
      <Alert kind="success" message={notice} onDismiss={() => setNotice('')} />

      <div className="toolbar">
        <button className="btn btn-primary" onClick={openNew}>
          + Tambah Peminjam
        </button>
      </div>

      <section className="panel">
        <div className="panel-head">
          <h3>Daftar Peminjam ({items.length})</h3>
        </div>
        {items.length === 0 ? (
          <p className="muted">Belum ada peminjam.</p>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>#</th>
                <th>Nama</th>
                <th>Email</th>
                <th>No. HP</th>
                <th className="num">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {items.map((p, i) => (
                <tr key={p.id}>
                  <td className="muted">{i + 1}</td>
                  <td>{p.name}</td>
                  <td>{p.email || '—'}</td>
                  <td>{p.phone || '—'}</td>
                  <td className="num actions">
                    <button className="btn btn-ghost btn-sm" onClick={() => openEdit(p)}>
                      Edit
                    </button>
                    <button className="btn btn-danger btn-sm" onClick={() => remove(p)}>
                      Hapus
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      {editing && (
        <Modal
          title={editing === 'new' ? 'Tambah Peminjam' : `Edit: ${editing.name}`}
          onClose={() => setEditing(null)}
          footer={
            <>
              <button className="btn btn-ghost" onClick={() => setEditing(null)}>
                Batal
              </button>
              <button className="btn btn-primary" form="borrower-form" disabled={busy}>
                Simpan
              </button>
            </>
          }
        >
          <form id="borrower-form" className="form" onSubmit={save}>
            <label>
              Nama Lengkap
              <input
                className="input"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                placeholder="mis. Budi Santoso"
                required
              />
            </label>
            <label>
              Email
              <input
                className="input"
                type="email"
                value={form.email}
                onChange={(e) => setForm({ ...form, email: e.target.value })}
                placeholder="mis. budi@example.com"
              />
            </label>
            <label>
              No. HP
              <input
                className="input"
                value={form.phone}
                onChange={(e) => setForm({ ...form, phone: e.target.value })}
                placeholder="mis. 0812-3456-7890"
              />
            </label>
          </form>
        </Modal>
      )}
    </div>
  )
}
