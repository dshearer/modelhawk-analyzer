import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import ReactMarkdown from 'react-markdown';
import { data } from './api';
import type { ConversationDetail } from './api';
import { formatDate } from './components';

type PrettyFormat = 'json' | 'markdown' | 'text';

type PrettyCandidate = {
  text: string;
  format: PrettyFormat;
};

type JsonTreeNodeProps = {
  label?: string;
  value: unknown;
  depth?: number;
  onRaw: (text: string) => void;
};

function shortHash(value: string | null | undefined) {
  if (!value) return 'N/A';
  if (value.length <= 16) return value;
  return `${value.slice(0, 8)}`;
}

function tryParseJSON(text: string): string | null {
  try {
    const parsed = JSON.parse(text);
    return JSON.stringify(parsed, null, 2);
  } catch {
    return null;
  }
}

function looksLikeMarkdown(text: string): boolean {
  if (text.trim().length === 0) return false;
  const markers = [
    /^#{1,6}\s/m,
    /```[\s\S]*```/m,
    /^\s*[-*+]\s+/m,
    /^\s*\d+\.\s+/m,
    /\[[^\]]+\]\([^\)]+\)/,
    /^>\s+/m,
  ];
  const score = markers.reduce((count, re) => count + (re.test(text) ? 1 : 0), 0);
  return score >= 2 || text.includes('\n\n');
}

function detectPrettyFormat(text: string): PrettyFormat {
  if (tryParseJSON(text) !== null) return 'json';
  if (looksLikeMarkdown(text)) return 'markdown';
  return 'text';
}

function collectNamedContentStrings(value: unknown, limit = 128): string[] {
  const queue: unknown[] = [value];
  const results: string[] = [];
  let visited = 0;

  while (queue.length > 0 && visited < limit) {
    const current = queue.shift();
    visited += 1;

    if (!current || typeof current !== 'object') {
      continue;
    }

    if (Array.isArray(current)) {
      for (const item of current) queue.push(item);
      continue;
    }

    const record = current as Record<string, unknown>;
    for (const [key, val] of Object.entries(record)) {
      if (key.toLowerCase() === 'content' && typeof val === 'string' && val.trim().length > 0) {
        results.push(val);
      }
      if (val && typeof val === 'object') {
        queue.push(val);
      }
    }
  }

  return results;
}

function getPrettyCandidate(value: unknown): PrettyCandidate | null {
  if (typeof value === 'string' && value.trim().length > 0) {
    return { text: value, format: detectPrettyFormat(value) };
  }

  const candidates = collectNamedContentStrings(value);
  if (candidates.length === 0) return null;

  const sorted = candidates.sort((a, b) => b.length - a.length);
  const best = sorted[0];
  return { text: best, format: detectPrettyFormat(best) };
}

function formatLeafValue(value: unknown): string {
  if (value === null) return 'null';
  if (typeof value === 'string') {
    return value
      .replace(/\\/g, '\\\\')
      .replace(/\n/g, '\\n')
      .replace(/\r/g, '\\r')
      .replace(/\t/g, '\\t');
  }
  if (typeof value === 'number' || typeof value === 'boolean') return String(value);
  return JSON.stringify(value);
}

async function copyTextToClipboard(text: string) {
  if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(text);
    return;
  }

  if (typeof document === 'undefined') return;
  const textarea = document.createElement('textarea');
  textarea.value = text;
  textarea.style.position = 'fixed';
  textarea.style.left = '-9999px';
  document.body.appendChild(textarea);
  textarea.focus();
  textarea.select();
  document.execCommand('copy');
  document.body.removeChild(textarea);
}

function getNodeEntries(value: unknown): { isArray: boolean; isObject: boolean; entries: Array<[string, unknown]> } {
  const isArray = Array.isArray(value);
  const isObject = Boolean(value) && typeof value === 'object' && !isArray;

  let entries: Array<[string, unknown]> = [];
  if (isArray) {
    entries = (value as unknown[]).map((item, idx) => [String(idx), item]);
  } else if (isObject) {
    entries = Object.entries(value as Record<string, unknown>);
  }

  return { isArray, isObject, entries };
}

function JsonTreeNode({ label, value, depth = 0, onRaw }: JsonTreeNodeProps) {
  const labelChain: string[] = label !== undefined ? [label] : [];
  let resolvedValue: unknown = value;
  let safety = 0;

  // Collapse single-child paths into a single label row.
  while (labelChain.length > 0 && safety < 64) {
    safety += 1;
    const lastLabel = labelChain[labelChain.length - 1];
    if (lastLabel.toLowerCase() === 'content') break;

    const current = getNodeEntries(resolvedValue);
    if (!(current.isArray || current.isObject) || current.entries.length !== 1) break;

    const [childKey, childValue] = current.entries[0];
    labelChain.push(current.isArray ? `[${childKey}]` : childKey);
    resolvedValue = childValue;
  }

  const resolved = getNodeEntries(resolvedValue);
  const isArray = resolved.isArray;
  const isObject = resolved.isObject;
  const isContainer = isArray || isObject;
  const entries = resolved.entries;

  const finalLabel = labelChain.length > 0 ? labelChain[labelChain.length - 1] : undefined;
  const isContentNode = finalLabel?.toLowerCase() === 'content';
  const contentCandidate = isContentNode ? getPrettyCandidate(resolvedValue) : null;
  const contentPrettyJSON = contentCandidate?.format === 'json' ? tryParseJSON(contentCandidate.text) : null;

  return (
    <div className="json-tree-node">
      <div className="json-tree-row">
        {labelChain.map((segment, idx) => (
          <span key={`${depth}-${segment}-${idx}`} className="json-tree-chain-segment">
            <span className="json-tree-key">{segment}</span>
            <span className="json-tree-sep">:</span>
          </span>
        ))}

        {!isContainer && !isContentNode && (
          <code className="json-tree-leaf">{formatLeafValue(resolvedValue)}</code>
        )}

      </div>

      {isContentNode && contentCandidate && (
        <div className="json-tree-content-panel">
          <div className="json-tree-content-actions">
            <button className="json-tree-action-btn" onClick={() => onRaw(contentCandidate.text)} title="Show original raw content">
              Raw
            </button>
            <button
              className="json-tree-action-btn json-tree-action-icon"
              onClick={() => void copyTextToClipboard(contentCandidate.text)}
              title="Copy content"
              aria-label="Copy content"
            >
              ⎘
            </button>
          </div>
          {contentCandidate.format === 'json' && contentPrettyJSON && (
            <pre className="json-block pretty-block json-tree-content-pretty">{contentPrettyJSON}</pre>
          )}
          {contentCandidate.format === 'markdown' && (
            <div className="markdown-view json-tree-content-pretty">
              <ReactMarkdown>{contentCandidate.text}</ReactMarkdown>
            </div>
          )}
          {contentCandidate.format === 'text' && (
            <pre className="json-block pretty-block json-tree-content-pretty">{contentCandidate.text}</pre>
          )}
          {isContainer && (
            <div className="json-tree-children">
              {entries.map(([entryKey, entryValue]) => (
                <JsonTreeNode
                  key={`${depth}-${entryKey}`}
                  label={isArray ? `[${entryKey}]` : entryKey}
                  value={entryValue}
                  depth={depth + 1}
                  onRaw={onRaw}
                />
              ))}
              {entries.length === 0 && <div className="json-tree-empty">(empty)</div>}
            </div>
          )}
        </div>
      )}

      {isContainer && !isContentNode && (
        <div className="json-tree-children">
          {entries.map(([entryKey, entryValue]) => (
            <JsonTreeNode
              key={`${depth}-${entryKey}`}
              label={isArray ? `[${entryKey}]` : entryKey}
              value={entryValue}
              depth={depth + 1}
              onRaw={onRaw}
            />
          ))}
          {entries.length === 0 && <div className="json-tree-empty">(empty)</div>}
        </div>
      )}
    </div>
  );
}

function JsonTree({ data, onRaw }: { data: unknown; onRaw: (text: string) => void }) {
  return (
    <div className="json-tree">
      <JsonTreeNode value={data} onRaw={onRaw} />
    </div>
  );
}

export default function ConversationDetailPage() {
  const { id } = useParams();
  const [item, setItem] = useState<ConversationDetail | null>(null);
  const [error, setError] = useState('');
  const [rawContent, setRawContent] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    data.conversation(parseInt(id))
      .then(setItem)
      .catch((e) => setError(e.message));
  }, [id]);

  const messages = item?.messages ?? [];
  if (error) return <div className="page"><div className="error-banner">{error}</div></div>;
  if (!item) return <div className="loading">Loading…</div>;

  return (
    <div className="page">
      <Link to="/conversations" className="back-link">← Back to Conversations</Link>
      <h2>Conversation #{item.id}</h2>

      <div className="detail-grid">
        <div className="detail-row">
          <span className="detail-label">ID</span>
          <span>{item.id}</span>
        </div>
        <div className="detail-row">
          <span className="detail-label">Messages</span>
          <span>{messages.length}</span>
        </div>
      </div>

      <h3>Messages</h3>
      <table className="data-table">
        <thead>
          <tr>
            <th>#</th>
            <th>App</th>
            <th>Sent At</th>
            <th>SHA</th>
            <th>Parent</th>
            <th>Content</th>
          </tr>
        </thead>
        <tbody>
          {messages.map((m, idx) => (
            <tr key={m.sha256}>
              <td>{idx + 1}</td>
              <td>{m.app}</td>
              <td>{formatDate(m.sent_at)}</td>
              <td className="mono">{shortHash(m.sha256)}</td>
              <td className="mono">{shortHash(m.parent_sha256)}</td>
              <td>
                <div className="message-content-cell">
                  <JsonTree data={m.content} onRaw={setRawContent} />
                </div>
              </td>
            </tr>
          ))}
          {messages.length === 0 && (
            <tr><td colSpan={6} className="empty">No messages found</td></tr>
          )}
        </tbody>
      </table>

      {rawContent !== null && (
        <div className="modal-overlay" role="dialog" aria-modal="true" onClick={() => setRawContent(null)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h4>Raw Content</h4>
              <button className="btn btn-sm" onClick={() => setRawContent(null)}>Close</button>
            </div>
            <div className="modal-body">
              <pre className="json-block pretty-block">{rawContent}</pre>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
