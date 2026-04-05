import { useEffect, useState } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { data, ApiError } from './api';
import type { PolicyRule, PolicyContent } from './api';
import { formatDate } from './components';

const emptyContent = (): PolicyContent => ({
  message_rules: [],
  conversation_rules: [],
});

function RuleList({
  title,
  rules,
  onChange,
}: {
  title: string;
  rules: PolicyRule[];
  onChange: (rules: PolicyRule[]) => void;
}) {
  const add = () => onChange([...rules, { description: '' }]);
  const remove = (i: number) => onChange(rules.filter((_, idx) => idx !== i));
  const update = (i: number, value: string) => {
    const next = rules.map((r, idx) => (idx === i ? { description: value } : r));
    onChange(next);
  };

  return (
    <div className="rule-section">
      <div className="rule-section-header">
        <h3>{title}</h3>
        <button type="button" className="btn btn-sm" onClick={add}>
          + Add Rule
        </button>
      </div>
      <table className="data-table">
        <thead>
          <tr>
            <th>#</th>
            <th>Description</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          {rules.map((rule, i) => (
            <tr key={i}>
              <td className="rule-index">{i + 1}</td>
              <td>
                <input
                  className="rule-input"
                  type="text"
                  value={rule.description}
                  onChange={(e) => update(i, e.target.value)}
                  placeholder="Describe this rule…"
                />
              </td>
              <td>
                <button
                  type="button"
                  className="btn btn-sm btn-danger"
                  onClick={() => remove(i)}
                >
                  Remove
                </button>
              </td>
            </tr>
          ))}
          {rules.length === 0 && (
            <tr>
              <td colSpan={3} className="empty">No rules — click "+ Add Rule" to add one</td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}

export default function PolicyDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const isNew = id === 'new';

  const [name, setName] = useState('');
  const [content, setContent] = useState<PolicyContent>(emptyContent());
  const [loading, setLoading] = useState(!isNew);
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [createdAt, setCreatedAt] = useState<string | null>(null);
  const [updatedAt, setUpdatedAt] = useState<string | null>(null);

  useEffect(() => {
    if (isNew) return;
    setLoading(true);
    data.policy(Number(id))
      .then((p) => {
        setName(p.name);
        setContent({
          message_rules: p.content.message_rules ?? [],
          conversation_rules: p.content.conversation_rules ?? [],
        });
        setCreatedAt(p.created_at);
        setUpdatedAt(p.updated_at);
      })
      .catch((e) => setError(e instanceof ApiError ? e.message : 'Failed to load policy'))
      .finally(() => setLoading(false));
  }, [id, isNew]);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      if (isNew) {
        const p = await data.createPolicy({ name, content });
        navigate(`/policies/${p.id}`, { replace: true });
      } else {
        const p = await data.updatePolicy(Number(id), { name, content });
        setUpdatedAt(p.updated_at);
      }
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    if (!confirm(`Delete policy "${name}"?`)) return;
    setDeleting(true);
    try {
      await data.deletePolicy(Number(id));
      navigate('/policies', { replace: true });
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Delete failed');
      setDeleting(false);
    }
  };

  if (loading) return <div className="loading">Loading…</div>;

  return (
    <div className="page">
      <Link to="/policies" className="back-link">← Policies</Link>
      <h2>{isNew ? 'New Policy' : 'Edit Policy'}</h2>

      {!isNew && createdAt && updatedAt && (
        <div className="detail-grid" style={{ marginBottom: '1.5rem' }}>
          <div className="detail-row">
            <span className="detail-label">ID</span>
            <span>{id}</span>
          </div>
          <div className="detail-row">
            <span className="detail-label">Created</span>
            <span>{formatDate(createdAt)}</span>
          </div>
          <div className="detail-row">
            <span className="detail-label">Updated</span>
            <span>{formatDate(updatedAt)}</span>
          </div>
        </div>
      )}

      {error && <div className="error-banner">{error}</div>}

      <form onSubmit={handleSave}>
        <div className="form-field">
          <label className="form-label" htmlFor="policy-name">Name</label>
          <input
            id="policy-name"
            className="form-input"
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Policy name"
            required
          />
        </div>

        <RuleList
          title="Message Rules"
          rules={content.message_rules}
          onChange={(rules) => setContent((c) => ({ ...c, message_rules: rules }))}
        />

        <RuleList
          title="Conversation Rules"
          rules={content.conversation_rules}
          onChange={(rules) => setContent((c) => ({ ...c, conversation_rules: rules }))}
        />

        <div className="form-actions">
          <button type="submit" className="btn btn-primary" disabled={saving}>
            {saving ? 'Saving…' : isNew ? 'Create Policy' : 'Save Changes'}
          </button>
          {!isNew && (
            <button
              type="button"
              className="btn btn-danger"
              onClick={handleDelete}
              disabled={deleting}
            >
              {deleting ? 'Deleting…' : 'Delete Policy'}
            </button>
          )}
        </div>
      </form>
    </div>
  );
}
