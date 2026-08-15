import { useEffect, useState } from 'react'
import { api } from '../api.js'
import Alert from './Alert.jsx'
import Modal from './Modal.jsx'

const EMPTY = { categoryId: '', title: '', author: '', description: '', stock: 1 }

export default function Books() {
  const [books, setBooks] = useState([])
  const [categories, setCategories] = useState([])
  const [filter, setFilter] = useState('')
  const [editing, setEditing] = useState(null) // null | 'new' | buku
  const [form, setForm] = useState(EMPTY)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)

  const load = () =>
    api.books(filter).then(setBooks).catch((e) => setError(e.message))
  useEffect(() => {
    api.categories().then(setCategories).catch((e) => setError(e.message))
  }, [])
  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [filter])

  function openNew() {
    setForm({ ...EMPTY, categoryId: categories[0]?.id || '' })
    setEditing('new')
  }
  function openEdit(b) {
    setForm({ categoryId: b.categoryId, title: b.title, author: b.author, description: b.description, stock: b.stock })
    setEditing(b)
  }

  async function save(e) {
    e.preventDefault()
    setBusy(true)
    setError('')
    setNotice('')
    try {
      if (editing === 'new') {
        await api.createBook(form)
        setNotice('Buku berhasil ditambahkan.')
      } else {
        await api.updateBook(editing.id, form)
        setNotice('Buku berhasil diperbarui.')
      }
      setEditing(null)
      await load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function remove(b) {
    if (!window.confirm(`Hapus buku "${b.title}"?`)) return
    setError('')
    setNotice('')
    try {
      await api.deleteBook(b.id)
      setNotice('Buku berhasil dihapus.')
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div>
      <header className="page-head">
        <h2>Buku</h2>
        <p>Judul buku beserta stok, kategori, dan jumlah yang sedang dipinjam.</p>
      </header>

      <Alert kind="error" message={error} onDismiss={() => setError('')} />
      <Alert kind="success" message={notice} onDismiss={() => setNotice('')} />

      <div className="toolbar">
        <select className="input" value={filter} onChange={(e) => setFilter(e.target.value)}>
          <option value="">Semua Kategori</option>
          {categories.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
        <button className="btn btn-primary" onClick={openNew}>
          + Tambah Buku
        </button>
      </div>

      <section className="panel">
        <div className="panel-head">
          <h3>Daftar Buku ({books.length})</h3>
        </div>
        {books.length === 0 ? (
          <p className="muted">Tidak ada buku pada filter ini.</p>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>Judul</th>
                <th>Kategori</th>
                <th>Penulis</th>
                <th className="num">Stok</th>
                <th className="num">Dipinjam</th>
                <th className="num">Tersedia</th>
                <th className="num">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {books.map((b) => (
                <tr key={b.id}>
                  <td>
                    {b.title}
                    {b.description && <div className="sub">{b.description}</div>}
                  </td>
                  <td>
                    <span className="badge badge-purple">{b.categoryName}</span>
                  </td>
                  <td>{b.author || '—'}</td>
                  <td className="num">{b.stock}</td>
                  <td className="num">
                    {b.borrowed > 0 ? <span className="badge badge-red">{b.borrowed}</span> : '0'}
                  </td>
                  <td className="num">
                    {b.available === 0 ? (
                      <span className="badge badge-red">Habis</span>
                    ) : (
                      <span className="badge badge-green">{b.available}</span>
                    )}
                  </td>
                  <td className="num actions">
                    <button className="btn btn-ghost btn-sm" onClick={() => openEdit(b)}>
                      Edit
                    </button>
                    <button className="btn btn-danger btn-sm" onClick={() => remove(b)}>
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
          title={editing === 'new' ? 'Tambah Buku' : `Edit: ${editing.title}`}
          onClose={() => setEditing(null)}
          footer={
            <>
              <button className="btn btn-ghost" onClick={() => setEditing(null)}>
                Batal
              </button>
              <button className="btn btn-primary" form="book-form" disabled={busy}>
                Simpan
              </button>
            </>
          }
        >
          <form id="book-form" className="form" onSubmit={save}>
            <label>
              Kategori
              <select
                className="input"
                value={form.categoryId}
                onChange={(e) => setForm({ ...form, categoryId: e.target.value })}
                required
              >
                <option value="">— pilih kategori —</option>
                {categories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Judul Buku
              <input
                className="input"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                placeholder="mis. Teknik Dasar Sepak Bola"
                required
              />
            </label>
            <label>
              Penulis
              <input
                className="input"
                value={form.author}
                onChange={(e) => setForm({ ...form, author: e.target.value })}
                placeholder="mis. Rudi Hartono"
              />
            </label>
            <label>
              Deskripsi (tentang apa buku ini)
              <textarea
                className="input"
                rows="2"
                value={form.description}
                onChange={(e) => setForm({ ...form, description: e.target.value })}
                placeholder="mis. Panduan teknik dasar bermain sepak bola"
              />
            </label>
            <label>
              Jumlah Stok
              <input
                className="input"
                type="number"
                min="0"
                value={form.stock}
                onChange={(e) => setForm({ ...form, stock: Number(e.target.value) })}
                required
              />
            </label>
          </form>
        </Modal>
      )}
    </div>
  )
}
