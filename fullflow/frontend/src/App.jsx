import { useState, useEffect, useCallback } from 'react';
import './App.css';

const AUTH_TOKEN_KEY = 'auth_token';
const REFRESH_TOKEN_KEY = 'auth_refresh_token';
const BACKEND_URL = import.meta.env.VITE_BACKEND_URL || 'http://localhost:8080';

function apiUrl(path) {
  return path.startsWith('http') ? path : `${BACKEND_URL}${path}`;
}

function getAuthHeaders() {
  const token = sessionStorage.getItem(AUTH_TOKEN_KEY);
  return token ? { Authorization: `Bearer ${token}` } : {};
}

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
  const [loading, setLoading] = useState({ health: true, api: true, items: false });
  const [crudError, setCrudError] = useState(null);

  const fetchItems = useCallback(() => {
    setLoading((l) => ({ ...l, items: true }));
    setCrudError(null);
    const headers = getAuthHeaders();
    return fetch(apiUrl('/api/items'), { headers })
      .then((res) => {
        if (!res.ok) throw new Error('not available');
        return res.json();
      })
      .then((data) => {
        setCrudAvailable(true);
        setItems(Array.isArray(data) ? data : []);
      })
      .catch(() => {
        setCrudAvailable(false);
        setCrudError('Could not load items.');
      })
      .finally(() => setLoading((l) => ({ ...l, items: false })));
  }, []);

  useEffect(() => {
    fetch(apiUrl('/health'))
      .then((res) => (res.ok ? res.json() : Promise.reject()))
      .then((data) => setHealth(data?.status === 'ok' ? 'ok' : 'error'))
      .catch(() => setHealth('error'))
      .finally(() => setLoading((l) => ({ ...l, health: false })));

    fetch(apiUrl('/api'))
      .then((res) => (res.ok ? res.json() : Promise.reject()))
      .then((data) => setApiMessage(data?.message || 'OK'))
      .catch(() => setApiMessage('Backend not reached'))
      .finally(() => setLoading((l) => ({ ...l, api: false })));
  }, []);

  useEffect(() => {
    fetchItems();
  }, [fetchItems]);

  // Refetch items when user logs in/out so scoped data is correct
  useEffect(() => {
    if (crudAvailable === true) fetchItems();
  }, [user]);

  // Read token and optional refresh_token from URL hash after Google redirect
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
      setAuthError(
        err === 'invalid_state' ? 'Invalid state' : err === 'no_code' ? 'No code from Google' : err === 'user_failed' ? 'Could not create user' : 'Login failed'
      );
      window.history.replaceState(null, '', window.location.pathname);
    }
  }, []);

  // Fetch current user when we have a token; on 401 try refresh token if available
  useEffect(() => {
    const token = sessionStorage.getItem(AUTH_TOKEN_KEY);
    if (!token) return;
    const tryAuth = (accessToken) => {
      return fetch(apiUrl('/auth/me'), { headers: { Authorization: `Bearer ${accessToken}` } }).then((res) => {
        if (res.status === 401) {
          const ref = sessionStorage.getItem(REFRESH_TOKEN_KEY);
          if (!ref) return Promise.reject(new Error('unauthorized'));
          return fetch(apiUrl('/auth/refresh'), {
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
    window.location.href = apiUrl('/auth/google');
  };

  const logout = () => {
    sessionStorage.removeItem(AUTH_TOKEN_KEY);
    sessionStorage.removeItem(REFRESH_TOKEN_KEY);
    setUser(null);
  };

  const addItem = (e) => {
    e.preventDefault();
    if (!newTitle.trim()) return;
    setCrudError(null);
    const id = String(Date.now());
    const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() };
    fetch(apiUrl('/api/items'), {
      method: 'POST',
      headers,
      body: JSON.stringify({ id, title: newTitle.trim() }),
    })
      .then((res) => (res.ok ? res.json() : Promise.reject()))
      .then((item) => {
        setItems((prev) => [...prev, item]);
        setNewTitle('');
      })
      .catch(() => setCrudError('Failed to add item.'));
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
    setCrudError(null);
    const headers = { 'Content-Type': 'application/json', ...getAuthHeaders() };
    fetch(apiUrl(`/api/items/${editingId}`), {
      method: 'PUT',
      headers,
      body: JSON.stringify({ id: editingId, title: editTitle.trim() }),
    })
      .then((res) => (res.ok ? res.json() : Promise.reject()))
      .then((updated) => {
        setItems((prev) => prev.map((i) => (i.id === updated.id ? updated : i)));
        cancelEdit();
      })
      .catch(() => setCrudError('Failed to update item.'));
  };

  const deleteItem = (id) => {
    setCrudError(null);
    fetch(apiUrl(`/api/items/${id}`), { method: 'DELETE', headers: getAuthHeaders() })
      .then((res) => {
        if (res.ok || res.status === 204) {
          setItems((prev) => prev.filter((i) => i.id !== id));
        } else {
          setCrudError('Failed to delete item.');
        }
      })
      .catch(() => setCrudError('Failed to delete item.'));
  };

  const healthLabel = loading.health ? 'Checking…' : health === 'ok' ? 'Backend connected' : health === 'error' ? 'Backend offline' : '…';
  const healthClass = loading.health ? 'pending' : health === 'ok' ? 'ok' : 'error';

  return (
    <div className="app">
      <header className="header">
        <h1>fullflow</h1>
        <p className="header-sub">Go backend + React frontend</p>
      </header>

      <section className="card">
        <h2>Status</h2>
        <div className="status-row">
          <span className={`badge ${healthClass}`}>{healthLabel}</span>
        </div>
        {apiMessage && <p className="api-message">API: {apiMessage}</p>}
      </section>

      <section className="card">
        <h2>Auth</h2>
        {authError && <p className="auth-error">{authError}</p>}
        {user ? (
          <div className="auth-user">
            <div className="auth-info">
              <p className="auth-logged-in">
                Logged in as <strong>{user.email}</strong>
                {user.name ? ` (${user.name})` : ''}
              </p>
              {user.user_id && <p className="auth-user-id">User ID: {user.user_id}</p>}
            </div>
            <button type="button" onClick={logout} className="btn btn-logout">
              Logout
            </button>
          </div>
        ) : (
          <div>
            <p className="crud-hint">Sign in with Google if the backend has OAuth configured.</p>
            <button type="button" onClick={loginWithGoogle} className="btn btn-google">
              Login with Google
            </button>
          </div>
        )}
      </section>

      {crudAvailable === true && (
        <section className="card">
          <h2>Items</h2>
          {user && <p className="crud-hint">Items are scoped to your account when logged in.</p>}
          {crudError && <p className="crud-error">{crudError}</p>}
          {loading.items ? (
            <p className="loading-msg">Loading items…</p>
          ) : (
            <>
              <ul className="items-list">
                {items.length === 0 && !editingId && <li className="items-list-empty">No items yet. Add one below.</li>}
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
                <button type="submit" className="btn btn-add">Add</button>
              </form>
            </>
          )}
        </section>
      )}

      {crudAvailable === false && !loading.items && (
        <section className="card">
          <h2>Items</h2>
          <p className="crud-hint">CRUD API not enabled. Generate a project with “Include basic CRUD” to use this.</p>
        </section>
      )}
    </div>
  );
}

export default App;
