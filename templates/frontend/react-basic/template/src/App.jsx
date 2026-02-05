import { useState, useEffect } from 'react';
import './App.css';

const AUTH_TOKEN_KEY = 'auth_token';
const REFRESH_TOKEN_KEY = 'auth_refresh_token';

function App() {
  const [health, setHealth] = useState(null);
  const [apiMessage, setApiMessage] = useState(null);
  const [items, setItems] = useState([]);
  const [newTitle, setNewTitle] = useState('');
  const [crudAvailable, setCrudAvailable] = useState(null);
  const [editingId, setEditingId] = useState(null);
  const [editTitle, setEditTitle] = useState('');
  const [user, setUser] = useState(null);
  const [authError, setAuthError] = useState(null);

  const fetchItems = () => {
    return fetch('/api/items')
      .then((res) => {
        if (!res.ok) throw new Error('not available');
        return res.json();
      })
      .then((data) => {
        setCrudAvailable(true);
        setItems(Array.isArray(data) ? data : []);
      })
      .catch(() => setCrudAvailable(false));
  };

  useEffect(() => {
    fetch('/health')
      .then((res) => res.ok ? res.json() : Promise.reject())
      .then((data) => setHealth(data?.status === 'ok' ? 'ok' : 'error'))
      .catch(() => setHealth('error'));

    fetch('/api')
      .then((res) => res.ok ? res.json() : Promise.reject())
      .then((data) => setApiMessage(data?.message || 'OK'))
      .catch(() => setApiMessage('Backend not reached'));
  }, []);

  useEffect(() => {
    fetchItems();
  }, []);

  // Read token and optional refresh_token from URL hash after Google redirect (#token=...&refresh_token=...)
  useEffect(() => {
    const hash = window.location.hash.slice(1);
    const params = new URLSearchParams(hash);
    const token = params.get('token');
    const refreshToken = params.get('refresh_token');
    if (token) {
      sessionStorage.setItem(AUTH_TOKEN_KEY, token);
      if (refreshToken) sessionStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
      window.history.replaceState(null, '', window.location.pathname + window.location.search);
    }
  }, []);

  // Check for auth error in query (?error=...)
  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const err = params.get('error');
    if (err) {
      setAuthError(err === 'invalid_state' ? 'Invalid state' : err === 'no_code' ? 'No code from Google' : 'Login failed');
      window.history.replaceState(null, '', window.location.pathname);
    }
  }, []);

  // Fetch current user when we have a token; on 401 try refresh token if available
  useEffect(() => {
    const token = sessionStorage.getItem(AUTH_TOKEN_KEY);
    if (!token) return;
    const tryAuth = (accessToken) => {
      return fetch('/auth/me', { headers: { Authorization: `Bearer ${accessToken}` } }).then((res) => {
        if (res.status === 401) {
          const ref = sessionStorage.getItem(REFRESH_TOKEN_KEY);
          if (!ref) return Promise.reject(new Error('unauthorized'));
          return fetch('/auth/refresh', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ refresh_token: ref }),
          })
            .then((r) => (r.ok ? r.json() : Promise.reject()))
            .then((data) => {
              if (data.token) {
                sessionStorage.setItem(AUTH_TOKEN_KEY, data.token);
                return tryAuth(data.token);
              }
              return Promise.reject();
            });
        }
        return res.ok ? res.json() : Promise.reject();
      });
    };
    tryAuth(token)
      .then((data) => data && data.email && setUser(data))
      .catch(() => {
        sessionStorage.removeItem(AUTH_TOKEN_KEY);
        sessionStorage.removeItem(REFRESH_TOKEN_KEY);
        setUser(null);
      });
  }, []);

  const loginWithGoogle = () => {
    setAuthError(null);
    window.location.href = '/auth/google';
  };

  const logout = () => {
    sessionStorage.removeItem(AUTH_TOKEN_KEY);
    sessionStorage.removeItem(REFRESH_TOKEN_KEY);
    setUser(null);
  };

  const addItem = (e) => {
    e.preventDefault();
    if (!newTitle.trim()) return;
    const id = String(Date.now());
    fetch('/api/items', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id, title: newTitle.trim() }),
    })
      .then((res) => res.ok ? res.json() : Promise.reject())
      .then((item) => {
        setItems((prev) => [...prev, item]);
        setNewTitle('');
      })
      .catch(() => {});
  };

  const startEdit = (item) => {
    setEditingId(item.id);
    setEditTitle(item.title);
  };

  const cancelEdit = () => {
    setEditingId(null);
    setEditTitle('');
  };

  const saveEdit = (e) => {
    e.preventDefault();
    if (!editingId || !editTitle.trim()) return;
    fetch(`/api/items/${editingId}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: editingId, title: editTitle.trim() }),
    })
      .then((res) => res.ok ? res.json() : Promise.reject())
      .then((updated) => {
        setItems((prev) => prev.map((i) => (i.id === updated.id ? updated : i)));
        cancelEdit();
      })
      .catch(() => {});
  };

  const deleteItem = (id) => {
    fetch(`/api/items/${id}`, { method: 'DELETE' })
      .then((res) => {
        if (res.ok || res.status === 204) {
          setItems((prev) => prev.filter((i) => i.id !== id));
        }
      })
      .catch(() => {});
  };

  return (
    <div className="app">
      <header className="header">
        <h1>__PROJECT_NAME__</h1>
        <p>Go backend + React frontend</p>
      </header>

      <section className="card">
        <h2>Status</h2>
        <div className="status-row">
          <span className={`badge ${health === 'ok' ? 'ok' : health === 'error' ? 'error' : 'pending'}`}>
            {health === 'ok' ? 'Backend connected' : health === 'error' ? 'Backend offline' : 'Checking…'}
          </span>
        </div>
        {apiMessage && (
          <p className="api-message">API: {apiMessage}</p>
        )}
      </section>

      <section className="card">
        <h2>Google Auth</h2>
        {authError && <p className="auth-error">{authError}</p>}
        {user ? (
          <div className="auth-user">
            <p className="auth-logged-in">Logged in as <strong>{user.email}</strong>{user.name ? ` (${user.name})` : ''}</p>
            <button type="button" onClick={logout} className="btn btn-logout">Logout</button>
          </div>
        ) : (
          <div>
            <p className="crud-hint">Sign in with your Google account (only works if backend has Google OAuth configured).</p>
            <button type="button" onClick={loginWithGoogle} className="btn btn-google">Login with Google</button>
          </div>
        )}
      </section>

      {crudAvailable === true && (
        <section className="card">
          <h2>Items (CRUD)</h2>
          <p className="crud-hint">Create, read, update, and delete items below.</p>
          <ul className="items-list">
            {items.length === 0 && !editingId && (
              <li className="items-list-empty">No items yet. Add one below.</li>
            )}
            {items.map((item) => (
              <li key={item.id} className="item-row">
                {editingId === item.id ? (
                  <form className="item-edit-form" onSubmit={saveEdit}>
                    <input
                      type="text"
                      value={editTitle}
                      onChange={(e) => setEditTitle(e.target.value)}
                      autoFocus
                      className="item-edit-input"
                    />
                    <button type="submit" className="btn btn-save">Save</button>
                    <button type="button" onClick={cancelEdit} className="btn btn-cancel">Cancel</button>
                  </form>
                ) : (
                  <>
                    <span className="item-content">
                      <strong>{item.id}</strong> — {item.title}
                    </span>
                    <span className="item-actions">
                      <button type="button" onClick={() => startEdit(item)} className="btn btn-edit">Edit</button>
                      <button type="button" onClick={() => deleteItem(item.id)} className="btn btn-delete">Delete</button>
                    </span>
                  </>
                )}
              </li>
            ))}
          </ul>
          <form className="add-form" onSubmit={addItem}>
            <input
              type="text"
              placeholder="New item title"
              value={newTitle}
              onChange={(e) => setNewTitle(e.target.value)}
            />
            <button type="submit">Add</button>
          </form>
        </section>
      )}

      {crudAvailable === false && (
        <section className="card">
          <h2>Items</h2>
          <p className="crud-hint">CRUD API not enabled. Generate a project with “Include basic CRUD” to use this.</p>
        </section>
      )}
    </div>
  );
}

export default App;
