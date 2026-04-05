import { useState, useEffect } from 'react';
import { request } from './api';
import type { ListResult } from './api';

interface Policy {
  id: number;
  policy: string;
  created_at: string;
  updated_at: string;
}

export default function PoliciesPage() {
  const [activeTab, setActiveTab] = useState<'message' | 'conversation'>('message');
  const [policies, setPolicies] = useState<Policy[]>([]);
  const [loading, setLoading] = useState(false);
  const [actionBusy, setActionBusy] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [editText, setEditText] = useState('');
  const [newPolicyText, setNewPolicyText] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    loadPolicies();
  }, [activeTab]);

  const loadPolicies = async () => {
    setLoading(true);
    setError('');
    try {
      const path = activeTab === 'message' ? '/policies/messages' : '/policies/conversations';
      const data = await request<ListResult<Policy>>(path);
      setPolicies(data.items || []);
    } catch (err) {
      setError(String(err));
    } finally {
      setLoading(false);
    }
  };

  const handleCreate = async () => {
    if (!newPolicyText.trim()) {
      setError('Policy cannot be empty');
      return;
    }
    setActionBusy(true);
    setError('');
    try {
      const path = activeTab === 'message' ? '/policies/messages' : '/policies/conversations';
      const created = await request<Policy>(path, {
        method: 'POST',
        body: JSON.stringify({ policy: newPolicyText }),
      });
      setPolicies((prev) => [created, ...prev]);
      setNewPolicyText('');
    } catch (err) {
      setError(String(err));
    } finally {
      setActionBusy(false);
    }
  };

  const handleUpdate = async (id: number) => {
    if (!editText.trim()) {
      setError('Policy cannot be empty');
      return;
    }
    setActionBusy(true);
    setError('');
    try {
      const path = activeTab === 'message' ? `/policies/messages/${id}` : `/policies/conversations/${id}`;
      const updated = await request<Policy>(path, {
        method: 'PUT',
        body: JSON.stringify({ policy: editText }),
      });
      setPolicies((prev) => prev.map((p) => (p.id === id ? updated : p)));
      setEditingId(null);
      setEditText('');
    } catch (err) {
      setError(String(err));
    } finally {
      setActionBusy(false);
    }
  };

  const handleDelete = async (id: number) => {
    if (!confirm('Delete this policy?')) return;
    setActionBusy(true);
    setError('');
    try {
      const path = activeTab === 'message' ? `/policies/messages/${id}` : `/policies/conversations/${id}`;
      await request(`${path}`, { method: 'DELETE' });
      setPolicies((prev) => prev.filter((p) => p.id !== id));
    } catch (err) {
      setError(String(err));
    } finally {
      setActionBusy(false);
    }
  };

  const startEdit = (id: number, text: string) => {
    setEditingId(id);
    setEditText(text);
  };

  return (
    <div style={{ padding: '20px', width: '100%', maxWidth: '100%', boxSizing: 'border-box', overflowX: 'hidden' }}>
      <h1>Policies</h1>

      <div style={{ marginBottom: '20px', borderBottom: '2px solid #444' }}>
        <button
          onClick={() => setActiveTab('message')}
          style={{
            padding: '12px 20px',
            marginRight: '10px',
            fontWeight: activeTab === 'message' ? 'bold' : 'normal',
            borderBottom: activeTab === 'message' ? '3px solid #0d6efd' : 'none',
            background: 'transparent',
            border: 'none',
            color: activeTab === 'message' ? '#0d6efd' : '#999',
            cursor: 'pointer',
            fontSize: '1rem',
            transition: 'color 0.2s',
          }}
        >
          Message Policies
        </button>
        <button
          onClick={() => setActiveTab('conversation')}
          style={{
            padding: '12px 20px',
            fontWeight: activeTab === 'conversation' ? 'bold' : 'normal',
            borderBottom: activeTab === 'conversation' ? '3px solid #0d6efd' : 'none',
            background: 'transparent',
            border: 'none',
            color: activeTab === 'conversation' ? '#0d6efd' : '#999',
            cursor: 'pointer',
            fontSize: '1rem',
            transition: 'color 0.2s',
          }}
        >
          Conversation Policies
        </button>
      </div>

      {error && (
        <div
          style={{
            padding: '12px',
            marginBottom: '20px',
            background: '#5a2525',
            color: '#ff9999',
            border: '1px solid #8b3a3a',
            borderRadius: '4px',
          }}
        >
          {error}
        </div>
      )}

      <div
        style={{
          marginBottom: '30px',
          padding: '20px',
          background: '#1a1a1a',
          borderRadius: '6px',
          border: '1px solid #333',
        }}
      >
        <h3 style={{ marginTop: 0, color: '#e0e0e0' }}>Create New {activeTab === 'message' ? 'Message' : 'Conversation'} Policy</h3>
        <textarea
          value={newPolicyText}
          onChange={(e) => setNewPolicyText(e.target.value)}
          placeholder="Enter policy text..."
          style={{
            width: '100%',
            padding: '12px',
            minHeight: '100px',
            fontFamily: 'monospace',
            marginBottom: '12px',
            borderRadius: '4px',
            border: '1px solid #444',
            background: '#0d0d0d',
            color: '#e0e0e0',
            fontSize: '0.9rem',
            boxSizing: 'border-box',
          }}
        />
        <button
          onClick={handleCreate}
          disabled={loading || actionBusy}
          style={{
            padding: '10px 20px',
            background: '#0d6efd',
            color: '#fff',
            border: 'none',
            borderRadius: '4px',
            cursor: loading || actionBusy ? 'not-allowed' : 'pointer',
            opacity: loading || actionBusy ? 0.6 : 1,
            fontWeight: 'bold',
          }}
        >
          Create
        </button>
      </div>

      {loading && <p style={{ color: '#999' }}>Loading...</p>}

      <div style={{ width: '100%', maxWidth: '100%' }}>
        {policies.length === 0 ? (
          <p style={{ color: '#999' }}>No policies found.</p>
        ) : (
          <div style={{ width: '100%', overflowX: 'auto' }}>
            <table
              style={{
                width: '100%',
                borderCollapse: 'collapse',
                marginTop: '20px',
                tableLayout: 'fixed',
              }}
            >
              <thead>
              <tr style={{ background: '#1a1a1a', borderBottom: '2px solid #444' }}>
                <th style={{ padding: '12px', textAlign: 'left', color: '#e0e0e0', fontWeight: 'bold' }}>ID</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#e0e0e0', fontWeight: 'bold' }}>Policy</th>
                <th style={{ padding: '12px', textAlign: 'left', color: '#e0e0e0', fontWeight: 'bold' }}>Created</th>
                <th style={{ padding: '12px', textAlign: 'center', color: '#e0e0e0', fontWeight: 'bold' }}>Actions</th>
              </tr>
              </thead>
              <tbody>
              {policies.map((policy, idx) => (
                <tr key={policy.id} style={{ borderBottom: '1px solid #333', background: idx % 2 === 0 ? '#0a0a0a' : '#121212' }}>
                  <td style={{ padding: '12px', color: '#0d6efd' }}>{policy.id}</td>
                  <td style={{ padding: '12px' }}>
                    {editingId === policy.id ? (
                      <textarea
                        value={editText}
                        onChange={(e) => setEditText(e.target.value)}
                        style={{
                          width: '100%',
                          padding: '8px',
                          minHeight: '60px',
                          fontFamily: 'monospace',
                          borderRadius: '4px',
                          border: '2px solid #0d6efd',
                          background: '#0d0d0d',
                          color: '#e0e0e0',
                          boxSizing: 'border-box',
                          fontSize: '0.9rem',
                        }}
                      />
                    ) : (
                      <code
                        style={{
                          display: 'block',
                          maxWidth: '100%',
                          whiteSpace: 'pre-wrap',
                          overflowWrap: 'anywhere',
                          wordBreak: 'break-word',
                          background: '#1a1a1a',
                          padding: '6px',
                          borderRadius: '3px',
                          color: '#b0b0b0',
                        }}
                      >
                        {policy.policy}
                      </code>
                    )}
                  </td>
                  <td style={{ padding: '12px', fontSize: '0.9em', color: '#888' }}>
                    {new Date(policy.created_at).toLocaleString()}
                  </td>
                  <td style={{ padding: '12px', textAlign: 'center' }}>
                    {editingId === policy.id ? (
                      <>
                        <button
                          onClick={() => handleUpdate(policy.id)}
                          disabled={loading || actionBusy}
                          style={{
                            padding: '6px 12px',
                            marginRight: '6px',
                            background: '#198754',
                            color: '#fff',
                            border: 'none',
                            borderRadius: '4px',
                            cursor: loading || actionBusy ? 'not-allowed' : 'pointer',
                            fontSize: '0.9rem',
                            fontWeight: 'bold',
                          }}
                        >
                          Save
                        </button>
                        <button
                          onClick={() => setEditingId(null)}
                          style={{
                            padding: '6px 12px',
                            background: '#6c757d',
                            color: '#fff',
                            border: 'none',
                            borderRadius: '4px',
                            cursor: 'pointer',
                            fontSize: '0.9rem',
                            fontWeight: 'bold',
                          }}
                        >
                          Cancel
                        </button>
                      </>
                    ) : (
                      <>
                        <button
                          onClick={() => startEdit(policy.id, policy.policy)}
                          disabled={loading || actionBusy}
                          style={{
                            padding: '6px 12px',
                            marginRight: '6px',
                            background: '#ffc107',
                            color: '#000',
                            border: 'none',
                            borderRadius: '4px',
                            cursor: loading || actionBusy ? 'not-allowed' : 'pointer',
                            fontSize: '0.9rem',
                            fontWeight: 'bold',
                          }}
                        >
                          Edit
                        </button>
                        <button
                          onClick={() => handleDelete(policy.id)}
                          disabled={loading || actionBusy}
                          style={{
                            padding: '6px 12px',
                            background: '#dc3545',
                            color: '#fff',
                            border: 'none',
                            borderRadius: '4px',
                            cursor: loading || actionBusy ? 'not-allowed' : 'pointer',
                            fontSize: '0.9rem',
                            fontWeight: 'bold',
                          }}
                        >
                          Delete
                        </button>
                      </>
                    )}
                  </td>
                </tr>
              ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
