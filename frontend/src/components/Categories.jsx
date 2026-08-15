import { useEffect, useState } from 'react'
import { api } from '../api.js'
import Alert from './Alert.jsx'

export default function Categories() {
  const [items, setItems] = useState([])
  const [name, setName] = useState('')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)

  const load = () => api.categories().then(setItems).catch((e) => setError(e.message))
  useEffect(() => {
    load()
  }, [])

  async function add(e) {
    e.preventDefault()
    setBusy(true)
    setError('')
    setNotice('')
    try {
      await api.createCategory(name)
      setName('')
      setNotice('Kategori berhasil ditambahkan.')
      await load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function remove(id, label) {
    if (!window.confirm(`Hapus kategori "${label}"?`)) return
    setError('')
    setNotice('')
    try {
      await api.deleteCategory(id)
      setNotice('Kategori berhasil dihapus.')
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div>
      <header className="page-head">
        <h2>Kategori Buku</h2>
        <p>Jenis-jenis buku di perpustakaan, misalnya Olahraga, Agama, Teknologi.</p>
      </header>

      <Alert kind="error" message={error} onDismiss={() => setError('')} />
      <Alert kind="success" message={notice} onDismiss={() => setNotice('')} />

      <section className="panel">
        <form className="inline-form" onSubmit={add}>
          <input
            className="input"
            placeholder="Nama kategori baru, mis. Sejarah"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
          />
          <button className="btn btn-primary" disabled={busy || !name.trim()}>
            + Tambah Kategori
          </button>
        </form>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h3>Daftar Kategori ({items.length})</h3>
        </div>
        {items.length === 0 ? (
          <p className="muted">Belum ada kategori.</p>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>#</th>
                <th>Nama Kategori</th>
                <th className="num">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {items.map((c, i) => (
                <tr key={c.id}>
                  <td className="muted">{i + 1}</td>
                  <td>{c.name}</td>
                  <td className="num">
                    <button className="btn btn-danger btn-sm" onClick={() => remove(c.id, c.name)}>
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
