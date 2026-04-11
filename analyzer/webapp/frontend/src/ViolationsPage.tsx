import { useEffect, useRef, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { data } from './api';
import type { ListResult, Violation } from './api';
import { JsonView, Pagination, formatDate } from './components';

function truncate(s: string, max = 120) {
  if (s.length <= max) return s;
  return `${s.slice(0, max)}…`;
}

function parseJSONText(s: string): unknown {
  try {
    return JSON.parse(s);
  } catch {
    return s;
  }
}

export default function ViolationsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const [result, setResult] = useState<ListResult<Violation> | null>(null);
  const [policyOptions, setPolicyOptions] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [policyMenuOpen, setPolicyMenuOpen] = useState(false);
  const [policySearch, setPolicySearch] = useState('');
  const policyMenuRef = useRef<HTMLDetailsElement | null>(null);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [deleting, setDeleting] = useState(false);

  const page = parseInt(searchParams.get('page') || '1');
  const type = searchParams.get('type') || '';
  const policyNames = searchParams.getAll('policy_name');
  const policyNamesKey = policyNames.join('\u001f');
  const ruleIndex = searchParams.get('rule_index') || '';
  const filteredPolicyOptions = policyOptions.filter((name) =>
    name.toLowerCase().includes(policySearch.trim().toLowerCase()),
  );

  const selectionKey = (v: Violation) => `${v.type}-${v.id}`;

  useEffect(() => {
    let cancelled = false;

    const fetchData = async () => {
      setLoading(true);
      try {
        const params = new URLSearchParams();
        params.set('page', String(page));
        if (type) params.set('type', type);
        if (ruleIndex) params.set('rule_index', ruleIndex);
        for (const policyName of policyNames) {
          params.append('policy_name', policyName);
        }
        const r = await data.violations(params);
        if (!cancelled) {
          setResult(r);
          setSelected(new Set());
        }
      } catch {
        // handled by auth context
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };

    fetchData();
    return () => {
      cancelled = true;
    };
  }, [page, policyNamesKey, ruleIndex, type]);

  useEffect(() => {
    data.violationPolicyNames().then(setPolicyOptions).catch(() => {});
  }, []);

  useEffect(() => {
    const onDocumentMouseDown = (event: MouseEvent) => {
      if (!policyMenuRef.current) return;
      const target = event.target;
      if (!(target instanceof Node)) return;
      if (!policyMenuRef.current.contains(target)) {
        setPolicyMenuOpen(false);
      }
    };

    document.addEventListener('mousedown', onDocumentMouseDown);
    return () => {
      document.removeEventListener('mousedown', onDocumentMouseDown);
    };
  }, []);

  useEffect(() => {
    if (!policyMenuOpen) {
      setPolicySearch('');
    }
  }, [policyMenuOpen]);

  const setFilter = (key: string, value: string) => {
    const next = new URLSearchParams(searchParams);
    if (value) {
      next.set(key, value);
    } else {
      next.delete(key);
    }
    next.set('page', '1');
    setSearchParams(next);
  };

  const setPolicyFilter = (values: string[]) => {
    const next = new URLSearchParams(searchParams);
    next.delete('policy_name');
    for (const value of values) {
      next.append('policy_name', value);
    }
    next.set('page', '1');
    setSearchParams(next);
  };

  const togglePolicy = (name: string) => {
    const next = new Set(policyNames);
    if (next.has(name)) {
      next.delete(name);
    } else {
      next.add(name);
    }
    setPolicyFilter(Array.from(next).sort((a, b) => a.localeCompare(b)));
  };

  const toggleRow = (key: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
  };

  const allVisibleKeys = result?.items.map(selectionKey) ?? [];
  const allVisibleSelected =
    allVisibleKeys.length > 0 && allVisibleKeys.every((k) => selected.has(k));

  const toggleAllVisible = () => {
    if (allVisibleSelected) {
      setSelected((prev) => {
        const next = new Set(prev);
        allVisibleKeys.forEach((k) => next.delete(k));
        return next;
      });
    } else {
      setSelected((prev) => {
        const next = new Set(prev);
        allVisibleKeys.forEach((k) => next.add(k));
        return next;
      });
    }
  };

  const deleteSelected = async () => {
    if (selected.size === 0 || deleting) return;
    setDeleting(true);
    try {
      const violations = (result?.items ?? [])
        .filter((v) => selected.has(selectionKey(v)))
        .map((v) => ({ id: v.id, type: v.type }));
      await data.deleteViolations(violations);
      // Refetch current page
      const params = new URLSearchParams();
      params.set('page', String(page));
      if (type) params.set('type', type);
      if (ruleIndex) params.set('rule_index', ruleIndex);
      for (const policyName of policyNames) {
        params.append('policy_name', policyName);
      }
      const r = await data.violations(params);
      setResult(r);
      setSelected(new Set());
    } catch {
      // handled by auth context
    } finally {
      setDeleting(false);
    }
  };

  return (
    <div className="page">
      <h2>Violations</h2>

      <div className="filters">
        <select value={type} onChange={(e) => setFilter('type', e.target.value)}>
          <option value="">All types</option>
          <option value="message">Message</option>
          <option value="conversation">Conversation</option>
        </select>
        <details
          className="policy-multi-select"
          ref={policyMenuRef}
          open={policyMenuOpen}
          onToggle={(e) => setPolicyMenuOpen(e.currentTarget.open)}
        >
          <summary>
            {policyNames.length === 0 ? 'All policies' : `${policyNames.length} selected`}
          </summary>
          <div className="policy-multi-menu">
            <input
              className="policy-search-input"
              type="text"
              value={policySearch}
              onChange={(e) => setPolicySearch(e.target.value)}
              placeholder="Search policies"
            />
            {filteredPolicyOptions.map((name) => (
              <label key={name} className="policy-multi-option">
                <input
                  type="checkbox"
                  checked={policyNames.includes(name)}
                  onChange={() => togglePolicy(name)}
                />
                <span>{name}</span>
              </label>
            ))}
            {filteredPolicyOptions.length === 0 && <div className="result-info">No matching policies</div>}
          </div>
        </details>
        {policyNames.length > 0 && (
          <button type="button" className="btn btn-sm" onClick={() => setPolicyFilter([])}>
            Clear policies
          </button>
        )}
        <input
          type="text"
          inputMode="numeric"
          pattern="[0-9]*"
          value={ruleIndex}
          onChange={(e) => setFilter('rule_index', e.target.value.replace(/\D/g, ''))}
          placeholder="Rule #"
        />
      </div>

      {policyNames.length > 0 && (
        <div className="policy-chips">
          {policyNames.map((name) => (
            <span key={name} className="policy-chip">{name}</span>
          ))}
        </div>
      )}

      {loading && !result && <div className="loading">Loading…</div>}
      {loading && result && <div className="result-info">Updating results…</div>}

      {result && (
        <>
          <div className="result-info">{result.total} total results</div>

          {selected.size > 0 && (
            <div className="selection-actions">
              <span className="result-info">{selected.size} selected</span>
              <button
                type="button"
                className="btn btn-sm btn-danger"
                onClick={deleteSelected}
                disabled={deleting}
              >
                {deleting ? 'Deleting…' : `Delete ${selected.size} violation${selected.size === 1 ? '' : 's'}`}
              </button>
            </div>
          )}

          <table className="data-table">
            <thead>
              <tr>
                <th>
                  <input
                    type="checkbox"
                    checked={allVisibleSelected}
                    onChange={toggleAllVisible}
                    title="Select all visible"
                  />
                </th>
                <th>ID</th>
                <th>Type</th>
                <th>Policy</th>
                <th>Rule #</th>
                <th>Corresponding Record</th>
                <th>Description</th>
                <th>Created</th>
              </tr>
            </thead>
            <tbody>
              {result.items.map((v) => (
                <tr key={`${v.type}-${v.id}`}>
                  <td>
                    <input
                      type="checkbox"
                      checked={selected.has(selectionKey(v))}
                      onChange={() => toggleRow(selectionKey(v))}
                    />
                  </td>
                  <td>{v.id}</td>
                  <td>{v.type}</td>
                  <td>{v.policy_name}</td>
                  <td>{v.rule_index}</td>
                  <td>
                    {v.type === 'conversation' && v.conversation_id ? (
                      <div>
                        <div>
                          <Link to={`/conversations/${v.conversation_id}`}>Conversation {v.conversation_id}</Link>
                        </div>
                        {v.conversation_app && <div className="result-info">App: {v.conversation_app}</div>}
                        {v.conversation_updated_at && (
                          <div className="result-info">Updated: {formatDate(v.conversation_updated_at)}</div>
                        )}
                      </div>
                    ) : (
                      <div>
                        {v.message_sha256 && <div className="mono">SHA: {truncate(v.message_sha256, 24)}</div>}
                        {v.message_app && <div className="result-info">App: {v.message_app}</div>}
                        {v.message_sent_at && <div className="result-info">Sent: {formatDate(v.message_sent_at)}</div>}
                        {v.message_content && (
                          <JsonView data={parseJSONText(v.message_content)} />
                        )}
                      </div>
                    )}
                  </td>
                  <td>{v.description}</td>
                  <td>{formatDate(v.created_at)}</td>
                </tr>
              ))}
              {result.items.length === 0 && (
                <tr><td colSpan={8} className="empty">No violations found</td></tr>
              )}
            </tbody>
          </table>

          <Pagination
            page={result.page}
            totalPages={result.total_pages}
            onPageChange={(p) => {
              const next = new URLSearchParams(searchParams);
              next.set('page', String(p));
              setSearchParams(next);
            }}
          />
        </>
      )}
    </div>
  );
}
