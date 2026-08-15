export default function Alert({ kind, message, onDismiss }) {
  if (!message) return null
  return (
    <div className={`alert alert-${kind}`}>
      <span>{message}</span>
      {onDismiss && (
        <button className="icon-btn" onClick={onDismiss} aria-label="Tutup">
          ✕
        </button>
      )}
    </div>
  )
}
