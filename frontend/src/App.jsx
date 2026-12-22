import { useEffect, useMemo, useState } from 'react';

// In development Vite proxies /api to the Go server (see vite.config.js).
// Set VITE_API_BASE_URL if the API runs somewhere else.
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '';

const PASSWORD_STALE_DAYS = 365;
const INACTIVE_DAYS = 90;

function formatDate(isoDate) {
  // Parse as UTC so the displayed day never shifts with the viewer's timezone.
  const date = new Date(`${isoDate}T00:00:00Z`);
  return date.toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    timeZone: 'UTC',
  });
}

function needsAttention(user) {
  return (
    !user.mfaEnabled ||
    user.daysSincePasswordChange > PASSWORD_STALE_DAYS ||
    user.daysSinceLastAccess > INACTIVE_DAYS
  );
}

export default function App() {
  const [users, setUsers] = useState([]);
  const [generatedAt, setGeneratedAt] = useState(null);
  const [status, setStatus] = useState('loading'); // loading | ready | error
  const [error, setError] = useState('');
  const [search, setSearch] = useState('');
  const [mfaFilter, setMfaFilter] = useState('all'); // all | yes | no
  const [attentionOnly, setAttentionOnly] = useState(false);
  const [sortBy, setSortBy] = useState('name'); // name | passwordAge | lastAccess

  async function loadUsers() {
    setStatus('loading');
    setError('');
    try {
      const response = await fetch(`${API_BASE_URL}/api/users`);
      if (!response.ok) {
        throw new Error(`API returned ${response.status}`);
      }
      const data = await response.json();
      setUsers(data.users);
      setGeneratedAt(data.generatedAt);
      setStatus('ready');
    } catch (err) {
      setError(
        'Could not load users. Make sure the Go backend is running on port 8080.',
      );
      setStatus('error');
    }
  }

  useEffect(() => {
    loadUsers();
  }, []);

  const summary = useMemo(
    () => ({
      total: users.length,
      mfaEnabled: users.filter((u) => u.mfaEnabled).length,
      stalePasswords: users.filter(
        (u) => u.daysSincePasswordChange > PASSWORD_STALE_DAYS,
      ).length,
      inactive: users.filter((u) => u.daysSinceLastAccess > INACTIVE_DAYS)
        .length,
    }),
    [users],
  );

  const visibleUsers = useMemo(() => {
    const filtered = users.filter((user) => {
      if (!user.name.toLowerCase().includes(search.trim().toLowerCase())) {
        return false;
      }
      if (mfaFilter === 'yes' && !user.mfaEnabled) return false;
      if (mfaFilter === 'no' && user.mfaEnabled) return false;
      if (attentionOnly && !needsAttention(user)) return false;
      return true;
    });

    const sorted = [...filtered];
    if (sortBy === 'passwordAge') {
      sorted.sort(
        (a, b) => b.daysSincePasswordChange - a.daysSincePasswordChange,
      );
    } else if (sortBy === 'lastAccess') {
      sorted.sort((a, b) => b.daysSinceLastAccess - a.daysSinceLastAccess);
    } else {
      sorted.sort((a, b) => a.name.localeCompare(b.name));
    }
    return sorted;
  }, [users, search, mfaFilter, attentionOnly, sortBy]);

  return (
    <main className="page">
      <header className="header">
        <div>
          <p className="eyebrow">StratoCloud</p>
          <h1>User Access Dashboard</h1>
          <p className="subtitle">
            Human users, password age, last access, and MFA status. Day counts
            are computed live by the Go API on every request.
          </p>
        </div>
        <button type="button" className="refresh" onClick={loadUsers}>
          Refresh
        </button>
      </header>

      <section className="cards" aria-label="Summary">
        <div className="card">
          <span className="card-value">{summary.total}</span>
          <span className="card-label">Total users</span>
        </div>
        <div className="card">
          <span className="card-value">{summary.mfaEnabled}</span>
          <span className="card-label">MFA enabled</span>
        </div>
        <div className="card warn">
          <span className="card-value">{summary.stalePasswords}</span>
          <span className="card-label">Password older than 1 year</span>
        </div>
        <div className="card warn">
          <span className="card-value">{summary.inactive}</span>
          <span className="card-label">Inactive for 90+ days</span>
        </div>
      </section>

      <section className="controls" aria-label="Filters">
        <label>
          Search by name
          <input
            type="search"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="e.g. Foo"
          />
        </label>
        <label>
          MFA status
          <select
            value={mfaFilter}
            onChange={(event) => setMfaFilter(event.target.value)}
          >
            <option value="all">All users</option>
            <option value="yes">MFA enabled</option>
            <option value="no">MFA not enabled</option>
          </select>
        </label>
        <label>
          Sort by
          <select
            value={sortBy}
            onChange={(event) => setSortBy(event.target.value)}
          >
            <option value="name">Name</option>
            <option value="passwordAge">Oldest password first</option>
            <option value="lastAccess">Longest inactive first</option>
          </select>
        </label>
        <label className="checkbox">
          <input
            type="checkbox"
            checked={attentionOnly}
            onChange={(event) => setAttentionOnly(event.target.checked)}
          />
          Needs attention only
        </label>
      </section>

      {status === 'loading' && <p className="message">Loading users…</p>}

      {status === 'error' && (
        <div className="message error" role="alert">
          <p>{error}</p>
          <button type="button" onClick={loadUsers}>
            Try again
          </button>
        </div>
      )}

      {status === 'ready' && (
        <>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th scope="col">Human User</th>
                  <th scope="col">Create Date</th>
                  <th scope="col">Password Changed Date</th>
                  <th scope="col">Days Since Change</th>
                  <th scope="col">Last Access Date</th>
                  <th scope="col">Days Since Access</th>
                  <th scope="col">MFA</th>
                </tr>
              </thead>
              <tbody>
                {visibleUsers.map((user) => {
                  const stalePassword =
                    user.daysSincePasswordChange > PASSWORD_STALE_DAYS;
                  const inactive = user.daysSinceLastAccess > INACTIVE_DAYS;
                  return (
                    <tr
                      key={user.id}
                      className={needsAttention(user) ? 'attention' : ''}
                    >
                      <th scope="row">{user.name}</th>
                      <td>{formatDate(user.createDate)}</td>
                      <td>{formatDate(user.passwordChangedDate)}</td>
                      <td>
                        <span className={stalePassword ? 'badge danger' : ''}>
                          {user.daysSincePasswordChange.toLocaleString()}
                          {stalePassword ? ' · over 1 year' : ''}
                        </span>
                      </td>
                      <td>{formatDate(user.lastAccessDate)}</td>
                      <td>
                        <span className={inactive ? 'badge warning' : ''}>
                          {user.daysSinceLastAccess.toLocaleString()}
                          {inactive ? ' · 90+ days' : ''}
                        </span>
                      </td>
                      <td>
                        <span
                          className={`badge ${user.mfaEnabled ? 'ok' : 'danger'}`}
                        >
                          {user.mfaEnabled ? 'Yes' : 'No'}
                        </span>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
            {visibleUsers.length === 0 && (
              <p className="message">No users match the current filters.</p>
            )}
          </div>
          <p className="footnote">
            Showing {visibleUsers.length} of {users.length} users
            {generatedAt
              ? ` · Data generated ${new Date(generatedAt).toLocaleString()}`
              : ''}
            . Rows are highlighted when MFA is off, the password is over a
            year old, or the user has been inactive for 90+ days.
          </p>
        </>
      )}
    </main>
  );
}
