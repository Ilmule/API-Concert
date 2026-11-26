import { useCallback, useEffect, useState } from 'react'
import './App.css'

// Toutes les requêtes passent par /api : le proxy de Vite les redirige vers
// le serveur Go (voir vite.config.js).
const API = '/api'

// Petite fonction qui évite de répéter le même fetch partout.
async function request(path, options = {}) {
  const res = await fetch(API + path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  if (res.status === 204) return null // DELETE réussi : pas de corps
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    throw new Error(
      data?.error || `L'API ne répond pas (code ${res.status}). Est-elle lancée ?`,
    )
  }
  return data
}

function formatDate(iso) {
  return new Date(iso + 'T00:00:00').toLocaleDateString('fr-FR', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })
}

/* ---------------------------- Concerts ---------------------------- */

function ConcertsTab({ artists, venues, setError }) {
  const [concerts, setConcerts] = useState([])
  const [city, setCity] = useState('')
  const [form, setForm] = useState({ date: '', artist_id: '', venue_id: '' })

  // Liste des villes sans doublon, tirée des lieux
  const cities = [...new Set(venues.map((v) => v.city))].sort()

  const load = useCallback(async () => {
    try {
      const query = city ? `?city=${encodeURIComponent(city)}` : ''
      setConcerts(await request('/concerts' + query))
    } catch (e) {
      setError(e.message)
    }
  }, [city, setError])

  useEffect(() => {
    load()
  }, [load])

  async function handleSubmit(e) {
    e.preventDefault()
    try {
      await request('/concerts', { method: 'POST', body: JSON.stringify(form) })
      setForm({ date: '', artist_id: '', venue_id: '' })
      setError('')
      load()
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleDelete(id) {
    if (!window.confirm('Supprimer ce concert ?')) return
    try {
      await request(`/concerts/${id}`, { method: 'DELETE' })
      setError('')
      load()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <section>
      <form className="add" onSubmit={handleSubmit}>
        <input
          type="date"
          required
          value={form.date}
          onChange={(e) => setForm({ ...form, date: e.target.value })}
        />
        <select
          required
          value={form.artist_id}
          onChange={(e) => setForm({ ...form, artist_id: e.target.value })}
        >
          <option value="">Artiste…</option>
          {artists.map((a) => (
            <option key={a.id} value={a.id}>
              {a.name}
            </option>
          ))}
        </select>
        <select
          required
          value={form.venue_id}
          onChange={(e) => setForm({ ...form, venue_id: e.target.value })}
        >
          <option value="">Lieu…</option>
          {venues.map((v) => (
            <option key={v.id} value={v.id}>
              {v.name} ({v.city})
            </option>
          ))}
        </select>
        <button className="primary" type="submit">
          Ajouter le concert
        </button>
      </form>

      <div className="toolbar">
        <label htmlFor="city">Ville</label>
        <select id="city" value={city} onChange={(e) => setCity(e.target.value)}>
          <option value="">Toutes les villes</option>
          {cities.map((c) => (
            <option key={c} value={c}>
              {c}
            </option>
          ))}
        </select>
      </div>

      {concerts.length === 0 ? (
        <p className="empty">Aucun concert pour le moment.</p>
      ) : (
        <ul className="list">
          {concerts.map((c) => (
            <li className="row" key={c.id}>
              <span className="date">{formatDate(c.date)}</span>
              <div className="main">
                <div className="title">{c.artist}</div>
                <div className="sub">
                  {c.venue}, {c.city} ({c.country})
                </div>
              </div>
              <button className="danger" onClick={() => handleDelete(c.id)}>
                Supprimer
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

/* ---------------------------- Artistes ---------------------------- */

function ArtistsTab({ artists, reload, setError }) {
  const [form, setForm] = useState({ name: '', genre: '' })
  const [openId, setOpenId] = useState(null)
  const [openConcerts, setOpenConcerts] = useState([])

  async function handleSubmit(e) {
    e.preventDefault()
    try {
      await request('/artists', { method: 'POST', body: JSON.stringify(form) })
      setForm({ name: '', genre: '' })
      setError('')
      reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleDelete(id) {
    if (!window.confirm('Supprimer cet artiste ?')) return
    try {
      await request(`/artists/${id}`, { method: 'DELETE' })
      setError('')
      reload()
    } catch (err) {
      setError(err.message) // ex. 409 : l'artiste a encore des concerts
    }
  }

  async function toggleConcerts(id) {
    if (openId === id) {
      setOpenId(null)
      return
    }
    try {
      setOpenConcerts(await request(`/artists/${id}/concerts`))
      setOpenId(id)
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <section>
      <form className="add" onSubmit={handleSubmit}>
        <input
          required
          placeholder="Nom"
          value={form.name}
          onChange={(e) => setForm({ ...form, name: e.target.value })}
        />
        <input
          placeholder="Genre"
          value={form.genre}
          onChange={(e) => setForm({ ...form, genre: e.target.value })}
        />
        <button className="primary" type="submit">
          Ajouter l'artiste
        </button>
      </form>

      {artists.length === 0 ? (
        <p className="empty">Aucun artiste pour le moment.</p>
      ) : (
        <ul className="list">
          {artists.map((a) => (
            <li key={a.id}>
              <div className="row">
                <div className="main">
                  <div className="title">{a.name}</div>
                  <div className="sub">{a.genre || 'Genre non précisé'}</div>
                </div>
                <button className="ghost" onClick={() => toggleConcerts(a.id)}>
                  {openId === a.id ? 'Masquer les concerts' : 'Voir les concerts'}
                </button>
                <button className="danger" onClick={() => handleDelete(a.id)}>
                  Supprimer
                </button>
              </div>
              {openId === a.id && (
                <ul className="sublist">
                  {openConcerts.length === 0 && <li>Aucun concert prévu.</li>}
                  {openConcerts.map((c) => (
                    <li key={c.id}>
                      {formatDate(c.date)} : {c.venue}, {c.city}
                    </li>
                  ))}
                </ul>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

/* ------------------------------ Lieux ------------------------------ */

function VenuesTab({ venues, reload, setError }) {
  const [form, setForm] = useState({ name: '', city: '', country: '' })

  async function handleSubmit(e) {
    e.preventDefault()
    try {
      await request('/venues', { method: 'POST', body: JSON.stringify(form) })
      setForm({ name: '', city: '', country: '' })
      setError('')
      reload()
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleDelete(id) {
    if (!window.confirm('Supprimer ce lieu ?')) return
    try {
      await request(`/venues/${id}`, { method: 'DELETE' })
      setError('')
      reload()
    } catch (err) {
      setError(err.message) // ex. 409 : le lieu a encore des concerts
    }
  }

  return (
    <section>
      <form className="add" onSubmit={handleSubmit}>
        <input
          required
          placeholder="Nom"
          value={form.name}
          onChange={(e) => setForm({ ...form, name: e.target.value })}
        />
        <input
          required
          placeholder="Ville"
          value={form.city}
          onChange={(e) => setForm({ ...form, city: e.target.value })}
        />
        <input
          required
          placeholder="Pays"
          value={form.country}
          onChange={(e) => setForm({ ...form, country: e.target.value })}
        />
        <button className="primary" type="submit">
          Ajouter le lieu
        </button>
      </form>

      {venues.length === 0 ? (
        <p className="empty">Aucun lieu pour le moment.</p>
      ) : (
        <ul className="list">
          {venues.map((v) => (
            <li className="row" key={v.id}>
              <div className="main">
                <div className="title">{v.name}</div>
                <div className="sub">
                  {v.city} ({v.country})
                </div>
              </div>
              <button className="danger" onClick={() => handleDelete(v.id)}>
                Supprimer
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

/* ------------------------------- App ------------------------------- */

function App() {
  const [tab, setTab] = useState('concerts')
  const [artists, setArtists] = useState([])
  const [venues, setVenues] = useState([])
  const [error, setError] = useState('')

  // Artistes et lieux sont chargés ici car plusieurs onglets en ont besoin
  // (le formulaire de concert utilise les deux listes).
  const loadArtists = useCallback(async () => {
    try {
      setArtists(await request('/artists'))
    } catch (e) {
      setError(e.message)
    }
  }, [])

  const loadVenues = useCallback(async () => {
    try {
      setVenues(await request('/venues'))
    } catch (e) {
      setError(e.message)
    }
  }, [])

  useEffect(() => {
    loadArtists()
    loadVenues()
  }, [loadArtists, loadVenues])

  const tabs = [
    ['concerts', 'Concerts'],
    ['artists', 'Artistes'],
    ['venues', 'Lieux'],
  ]

  return (
    <main className="app">
      <h1>Concerts</h1>

      <nav className="tabs">
        {tabs.map(([key, label]) => (
          <button
            key={key}
            className={tab === key ? 'active' : ''}
            onClick={() => {
              setTab(key)
              setError('')
            }}
          >
            {label}
          </button>
        ))}
      </nav>

      {error && (
        <div className="error" role="alert">
          <span>{error}</span>
          <button onClick={() => setError('')} aria-label="Fermer">
            ×
          </button>
        </div>
      )}

      {tab === 'concerts' && (
        <ConcertsTab artists={artists} venues={venues} setError={setError} />
      )}
      {tab === 'artists' && (
        <ArtistsTab artists={artists} reload={loadArtists} setError={setError} />
      )}
      {tab === 'venues' && (
        <VenuesTab venues={venues} reload={loadVenues} setError={setError} />
      )}
    </main>
  )
}

export default App
