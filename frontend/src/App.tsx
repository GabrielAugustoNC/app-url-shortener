import { useEffect, useState } from 'react'
import { deleteURL, listURLs, shorten } from './api'
import type { URLEntry } from './types'

export default function App() {
  const [input, setInput]       = useState('')
  const [loading, setLoading]   = useState(false)
  const [error, setError]       = useState<string | null>(null)
  const [result, setResult]     = useState<URLEntry | null>(null)
  const [copied, setCopied]     = useState(false)
  const [urls, setUrls]         = useState<URLEntry[]>([])

  useEffect(() => { listURLs().then(setUrls).catch(console.error) }, [])

  async function handleShorten(e: React.FormEvent) {
    e.preventDefault()
    setError(null); setResult(null)
    setLoading(true)
    try {
      const entry = await shorten(input.trim())
      setResult(entry)
      setUrls(prev => [entry, ...prev])
      setInput('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error')
    } finally {
      setLoading(false)
    }
  }

  async function handleCopy(url: string) {
    await navigator.clipboard.writeText(url).catch(console.error)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  async function handleDelete(code: string) {
    await deleteURL(code)
    setUrls(prev => prev.filter(u => u.code !== code))
    if (result?.code === code) setResult(null)
  }

  const baseUrl = window.location.origin

  return (
    <div className="layout">
      <h1>URL Shortener</h1>
      <p className="subtitle">Shorten URLs and track click statistics. Powered by Go + Redis.</p>

      <div className="card">
        <h2>Shorten a URL</h2>
        <form onSubmit={handleShorten}>
          <div className="row">
            <input
              type="url"
              required
              placeholder="https://example.com/very/long/url"
              value={input}
              onChange={e => setInput(e.target.value)}
            />
            <button type="submit" disabled={loading}>
              {loading ? 'Shortening…' : 'Shorten'}
            </button>
          </div>
          {error && <p className="error">{error}</p>}
        </form>

        {result && (
          <div className="result-box">
            <div className="short-url">
              {result.shortUrl ?? `${baseUrl}/${result.code}`}
              <button
                className="btn-sm"
                style={{ marginLeft: '0.75rem' }}
                onClick={() => handleCopy(result.shortUrl ?? `${baseUrl}/${result.code}`)}
              >
                Copy
              </button>
              {copied && <span className="copied">Copied!</span>}
            </div>
            <div className="long-url">→ {result.longUrl}</div>
          </div>
        )}
      </div>

      <div className="card">
        <h2>All shortened URLs ({urls.length})</h2>
        {urls.length === 0 ? (
          <p className="empty">No URLs shortened yet.</p>
        ) : (
          <div className="url-list">
            {urls.map(u => (
              <div key={u.code} className="url-item">
                <span className="code">/{u.code}</span>
                <span className="long" title={u.longUrl}>{u.longUrl}</span>
                <span className="clicks">{u.clicks} clicks</span>
                <div className="actions">
                  <button
                    className="btn-sm"
                    onClick={() => handleCopy(`${baseUrl}/${u.code}`)}
                  >
                    Copy
                  </button>
                  <button
                    className="btn-sm btn-danger"
                    onClick={() => handleDelete(u.code)}
                  >
                    Delete
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
