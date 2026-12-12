import React, { useCallback, useEffect, useState } from 'react';
import { AlertTriangle, CheckCircle2, Clock, Loader2, XCircle } from 'lucide-react';
import { api, ApiError } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { Asset, DowntimeCategory, DowntimeEvent } from '../types/api';

const CATEGORIES: { id: DowntimeCategory; label: string }[] = [
  { id: 'mechanical', label: 'Mechanical' },
  { id: 'electrical', label: 'Electrical' },
  { id: 'tooling', label: 'Tooling' },
  { id: 'operator_error', label: 'Operator' },
  { id: 'supply_chain', label: 'Material / Supply' },
  { id: 'utility_outage', label: 'Utility / Power' },
  { id: 'software', label: 'Software / PLC' },
  { id: 'other', label: 'Other' },
];

export const DowntimePage: React.FC<{ initialAssetId?: string | null }> = ({
  initialAssetId,
}) => {
  const { activeFacility } = useAuth();
  const [assets, setAssets] = useState<Asset[]>([]);
  const [events, setEvents] = useState<DowntimeEvent[]>([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState<'all' | 'open' | 'resolved'>('all');

  // Quick-log form
  const [assetId, setAssetId] = useState('');
  const [category, setCategory] = useState<DowntimeCategory>('mechanical');
  const [description, setDescription] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const loadData = useCallback(async () => {
    if (!activeFacility) return;
    setLoading(true);
    try {
      const [astRes, dtRes] = await Promise.all([
        api.assets.list(activeFacility.id),
        api.downtime.list(activeFacility.id, filter === 'all' ? undefined : filter),
      ]);
      const activeAssets = (astRes.items || []).filter((a) => a.status !== 'retired');
      setAssets(activeAssets);
      setEvents(dtRes.items || []);
      if (initialAssetId && activeAssets.some((a) => a.id === initialAssetId)) {
        setAssetId(initialAssetId);
      } else if (activeAssets.length > 0 && !assetId) {
        setAssetId(activeAssets[0].id);
      }
    } finally {
      setLoading(false);
    }
  }, [activeFacility, filter, assetId, initialAssetId]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleReport = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeFacility || !assetId) return;
    setError(null);
    setSuccessMsg(null);
    setSubmitting(true);
    try {
      await api.downtime.report(activeFacility.id, {
        asset_id: assetId,
        category,
        description,
        started_at: new Date().toISOString(),
      });
      setDescription('');
      setSuccessMsg('Downtime event logged successfully.');
      await loadData();
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.detail || err.message);
      } else {
        setError('Failed to log downtime event');
      }
    } finally {
      setSubmitting(false);
    }
  };

  const handleResolve = async (eventId: string) => {
    if (!activeFacility) return;
    try {
      await api.downtime.resolve(activeFacility.id, eventId, {
        ended_at: new Date().toISOString(),
      });
      await loadData();
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to resolve event');
    }
  };

  const handleCancel = async (eventId: string) => {
    if (!activeFacility) return;
    if (!confirm('Cancel this downtime event?')) return;
    try {
      await api.downtime.cancel(activeFacility.id, eventId);
      await loadData();
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to cancel event');
    }
  };

  if (!activeFacility) return null;

  const assetMap = new Map(assets.map((a) => [a.id, a]));
  const openAssetIds = new Set(events.filter((e) => e.status === 'open').map((e) => e.asset_id));

  const formatDuration = (start: string, end: string | null) => {
    const startMs = new Date(start).getTime();
    const endMs = end ? new Date(end).getTime() : Date.now();
    const mins = Math.max(0, Math.round((endMs - startMs) / 60000));
    if (mins < 60) return `${mins}m`;
    const h = Math.floor(mins / 60);
    const m = mins % 60;
    return `${h}h ${m}m`;
  };

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-slate-900">Downtime Quick-Log & Events</h2>
        <p className="text-sm text-slate-500">
          Report machine stoppages immediately. Each asset can have at most one open downtime event.
        </p>
      </div>

      {/* Quick-Log Card */}
      <div className="bg-white rounded-xl border border-slate-200 shadow-sm p-5">
        <h3 className="text-base font-semibold text-slate-900 mb-4 flex items-center gap-2">
          <AlertTriangle className="w-5 h-5 text-red-500" />
          Report New Downtime
        </h3>

        {error && (
          <div className="mb-4 bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-lg text-sm">
            {error}
          </div>
        )}
        {successMsg && (
          <div className="mb-4 bg-emerald-50 border border-emerald-200 text-emerald-700 px-4 py-3 rounded-lg text-sm">
            {successMsg}
          </div>
        )}

        {assets.length === 0 ? (
          <p className="text-sm text-slate-500">
            No active assets found. Register an asset in the Assets & Lines tab first.
          </p>
        ) : (
          <form onSubmit={handleReport} className="space-y-4">
            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1.5">
                Select Asset
              </label>
              <select
                value={assetId}
                onChange={(e) => setAssetId(e.target.value)}
                className="w-full px-3 py-2.5 border border-slate-300 rounded-lg text-sm bg-white focus:outline-none focus:ring-2 focus:ring-amber-500"
              >
                {assets.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.asset_code} — {a.name}
                    {openAssetIds.has(a.id) ? ' (Currently Down)' : ''}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1.5">
                Failure Category
              </label>
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
                {CATEGORIES.map((c) => (
                  <button
                    key={c.id}
                    type="button"
                    onClick={() => setCategory(c.id)}
                    className={`py-2.5 px-3 rounded-lg text-xs font-semibold border transition-colors ${
                      category === c.id
                        ? 'bg-slate-900 text-white border-slate-900'
                        : 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'
                    }`}
                  >
                    {c.label}
                  </button>
                ))}
              </div>
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1.5">
                Description / Symptoms
              </label>
              <textarea
                required
                rows={2}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Describe what happened (e.g., Main hydraulic pressure drop on press)..."
                className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-amber-500"
              />
            </div>

            <button
              type="submit"
              disabled={submitting}
              className="w-full sm:w-auto bg-red-600 hover:bg-red-700 text-white font-semibold px-6 py-2.5 rounded-lg text-sm transition-colors flex items-center justify-center gap-2 disabled:opacity-60"
            >
              {submitting && <Loader2 className="w-4 h-4 animate-spin" />}
              Log Downtime Event
            </button>
          </form>
        )}
      </div>

      {/* Events List */}
      <div className="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
        <div className="px-5 py-4 border-b border-slate-200 flex flex-wrap items-center justify-between gap-3">
          <h3 className="font-semibold text-slate-900">Downtime History</h3>
          <div className="flex gap-1 bg-slate-100 p-1 rounded-lg">
            {(['all', 'open', 'resolved'] as const).map((tab) => (
              <button
                key={tab}
                onClick={() => setFilter(tab)}
                className={`px-3 py-1 rounded-md text-xs font-semibold capitalize transition-colors ${
                  filter === tab
                    ? 'bg-white text-slate-900 shadow-sm'
                    : 'text-slate-600 hover:text-slate-900'
                }`}
              >
                {tab}
              </button>
            ))}
          </div>
        </div>

        {loading ? (
          <div className="p-8 flex justify-center">
            <Loader2 className="w-6 h-6 animate-spin text-amber-500" />
          </div>
        ) : events.length === 0 ? (
          <div className="p-8 text-center text-sm text-slate-500">
            No downtime events found for this filter.
          </div>
        ) : (
          <div className="divide-y divide-slate-100">
            {events.map((ev) => {
              const ast = assetMap.get(ev.asset_id);
              const isOpen = ev.status === 'open';
              return (
                <div
                  key={ev.id}
                  className="p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
                >
                  <div className="space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono text-xs font-bold bg-slate-100 px-2 py-0.5 rounded text-slate-800">
                        {ast?.asset_code || 'ASSET'}
                      </span>
                      <span className="text-xs font-semibold uppercase px-2 py-0.5 rounded bg-slate-100 text-slate-700">
                        {ev.category.replace('_', ' ')}
                      </span>
                      <span
                        className={`text-xs font-semibold uppercase px-2 py-0.5 rounded-full ${
                          isOpen
                            ? 'bg-red-100 text-red-700'
                            : ev.status === 'resolved'
                            ? 'bg-emerald-100 text-emerald-700'
                            : 'bg-slate-200 text-slate-600'
                        }`}
                      >
                        {ev.status}
                      </span>
                      <span className="inline-flex items-center gap-1 text-xs text-slate-500 font-medium">
                        <Clock className="w-3.5 h-3.5" />
                        {formatDuration(ev.started_at, ev.ended_at)}
                      </span>
                    </div>
                    <p className="text-sm text-slate-800">{ev.description}</p>
                    <p className="text-xs text-slate-400">
                      Started: {new Date(ev.started_at).toLocaleString()}
                      {ev.ended_at && ` • Ended: ${new Date(ev.ended_at).toLocaleString()}`}
                    </p>
                  </div>

                  {isOpen && (
                    <div className="flex items-center gap-2 shrink-0">
                      <button
                        onClick={() => handleResolve(ev.id)}
                        className="inline-flex items-center gap-1.5 bg-emerald-600 hover:bg-emerald-700 text-white px-3.5 py-2 rounded-lg text-xs font-semibold transition-colors"
                      >
                        <CheckCircle2 className="w-4 h-4" />
                        Resolve
                      </button>
                      <button
                        onClick={() => handleCancel(ev.id)}
                        className="inline-flex items-center gap-1 bg-slate-100 hover:bg-slate-200 text-slate-700 px-3 py-2 rounded-lg text-xs font-semibold transition-colors"
                      >
                        <XCircle className="w-4 h-4" />
                        Cancel
                      </button>
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
};
