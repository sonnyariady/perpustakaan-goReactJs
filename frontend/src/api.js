// Basis URL API. Default kosong = same-origin /api (dipakai saat development
// via proxy Vite, dan di produksi karena frontend & API satu project Vercel).
// Hanya isi VITE_API_URL bila backend di-deploy terpisah.
const BASE = (import.meta.env.VITE_API_URL || '').replace(/\/$/, '')

async function req(path, options = {}) {
  const res = await fetch(`${BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || 'Terjadi kesalahan pada server')
  }
  return data
}

export const api = {
  stats: () => req('/api/stats'),

  categories: () => req('/api/categories'),
  createCategory: (name) =>
    req('/api/categories', { method: 'POST', body: JSON.stringify({ name }) }),
  deleteCategory: (id) => req(`/api/categories/${id}`, { method: 'DELETE' }),

  books: (categoryId) => req('/api/books' + (categoryId ? `?categoryId=${categoryId}` : '')),
  createBook: (book) => req('/api/books', { method: 'POST', body: JSON.stringify(book) }),
  updateBook: (id, book) => req(`/api/books/${id}`, { method: 'PUT', body: JSON.stringify(book) }),
  deleteBook: (id) => req(`/api/books/${id}`, { method: 'DELETE' }),

  borrowers: () => req('/api/borrowers'),
  createBorrower: (b) => req('/api/borrowers', { method: 'POST', body: JSON.stringify(b) }),
  updateBorrower: (id, b) => req(`/api/borrowers/${id}`, { method: 'PUT', body: JSON.stringify(b) }),
  deleteBorrower: (id) => req(`/api/borrowers/${id}`, { method: 'DELETE' }),

  loans: () => req('/api/loans'),
  createLoan: (l) => req('/api/loans', { method: 'POST', body: JSON.stringify(l) }),
  returnLoan: (id) => req(`/api/loans/${id}/return`, { method: 'POST' }),
  deleteLoan: (id) => req(`/api/loans/${id}`, { method: 'DELETE' }),
}
