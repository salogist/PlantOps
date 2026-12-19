import React, { useCallback, useEffect, useState } from 'react';
import {
  CheckCircle2,
  Loader2,
  MessageSquarePlus,
  Plus,
  Wrench,
  X,
} from 'lucide-react';
import { api, ApiError } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type {
  Asset,
  DowntimeEvent,
  WorkOrder,
  WorkOrderNote,
  WorkOrderPriority,
  WorkOrderStatus,
} from '../types/api';

export const WorkOrdersPage: React.FC = () => {
  const { activeFacility } = useAuth();
  const [workOrders, setWorkOrders] = useState<WorkOrder[]>([]);
  const [assets, setAssets] = useState<Asset[]>([]);
  const [openDowntimes, setOpenDowntimes] = useState<DowntimeEvent[]>([]);
  const [loading, setLoading] = useState(true);
  const [statusFilter, setStatusFilter] = useState<string>('all');

  // Create modal
  const [showCreate, setShowCreate] = useState(false);
  const [assetId, setAssetId] = useState('');
  const [downtimeId, setDowntimeId] = useState('');
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [priority, setPriority] = useState<WorkOrderPriority>('normal');
  const [createError, setCreateError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  // Detail modal
  const [selectedWO, setSelectedWO] = useState<WorkOrder | null>(null);
  const [notes, setNotes] = useState<WorkOrderNote[]>([]);
  const [newNote, setNewNote] = useState('');
  const [resolutionSummary, setResolutionSummary] = useState('');
  const [detailError, setDetailError] = useState<string | null>(null);

  const loadData = useCallback(async () => {
    if (!activeFacility) return;
    setLoading(true);
    try {
      const [woRes, astRes, dtRes] = await Promise.all([
        api.workOrders.list(
          activeFacility.id,
          statusFilter === 'all' ? undefined : statusFilter
        ),
        api.assets.list(activeFacility.id),
        api.downtime.list(activeFacility.id, 'open'),
      ]);
      setWorkOrders(woRes.items || []);
      const activeAssets = (astRes.items || []).filter((a) => a.status !== 'retired');
      setAssets(activeAssets);
      setOpenDowntimes(dtRes.items || []);
      if (activeAssets.length > 0 && !assetId) {
        setAssetId(activeAssets[0].id);
      }
    } finally {
      setLoading(false);
    }
  }, [activeFacility, statusFilter, assetId]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const openDetail = async (wo: WorkOrder) => {
    setSelectedWO(wo);
    setDetailError(null);
    setResolutionSummary('');
    setNewNote('');
    if (!activeFacility) return;
    try {
      const res = await api.workOrders.listNotes(activeFacility.id, wo.id);
      setNotes(res);
    } catch {
      setNotes([]);
    }
  };

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeFacility || !assetId) return;
    setCreateError(null);
    setSubmitting(true);
    try {
      await api.workOrders.create(activeFacility.id, {
        asset_id: assetId,
        downtime_event_id: downtimeId || null,
        title,
        description,
        priority,
      });
      setTitle('');
      setDescription('');
      setDowntimeId('');
      setShowCreate(false);
      await loadData();
    } catch (err) {
      setCreateError(err instanceof ApiError ? err.detail || err.message : 'Failed to create work order');
    } finally {
      setSubmitting(false);
    }
  };

  const handleStatusChange = async (newStatus: WorkOrderStatus) => {
    if (!activeFacility || !selectedWO) return;
    setDetailError(null);
    try {
      const updated = await api.workOrders.updateStatus(activeFacility.id, selectedWO.id, newStatus);
      setSelectedWO(updated);
      await loadData();
    } catch (err) {
      setDetailError(err instanceof ApiError ? err.detail || err.message : 'Failed to update status');
    }
  };

  const handleAddNote = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeFacility || !selectedWO || !newNote.trim()) return;
    setDetailError(null);
    try {
      const created = await api.workOrders.addNote(activeFacility.id, selectedWO.id, newNote);
      setNotes((prev) => [...prev, created]);
      setNewNote('');
    } catch (err) {
      setDetailError(err instanceof ApiError ? err.detail || err.message : 'Failed to add note');
    }
  };

  const handleComplete = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeFacility || !selectedWO) return;
    setDetailError(null);
    try {
      const completed = await api.workOrders.complete(activeFacility.id, selectedWO.id, {
        resolution_summary: resolutionSummary,
        completed_at: new Date().toISOString(),
      });
      setSelectedWO(completed);
      await loadData();
    } catch (err) {
      setDetailError(err instanceof ApiError ? err.detail || err.message : 'Failed to complete work order');
    }
  };

  if (!activeFacility) return null;
  const assetMap = new Map(assets.map((a) => [a.id, a]));

  const priorityColors: Record<WorkOrderPriority, string> = {
    low: 'bg-slate-100 text-slate-700',
    normal: 'bg-blue-100 text-blue-800',
    high: 'bg-amber-100 text-amber-800',
    critical: 'bg-red-100 text-red-800',
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h2 className="text-2xl font-bold text-slate-900">Maintenance Work Orders</h2>
          <p className="text-sm text-slate-500">Track repairs, technician notes, and completion summaries.</p>
        </div>
        <button
          onClick={() => {
            setShowCreate(true);
            setCreateError(null);
          }}
          className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white px-4 py-2 rounded-lg text-sm font-semibold shadow-sm transition-colors"
        >
          <Plus className="w-4 h-4" />
          Create Work Order
        </button>
      </div>

      {/* Filter Tabs */}
      <div className="flex flex-wrap gap-1 bg-slate-200/70 p-1 rounded-lg w-fit">
        {['all', 'open', 'in_progress', 'on_hold', 'completed'].map((st) => (
          <button
            key={st}
            onClick={() => setStatusFilter(st)}
            className={`px-3 py-1.5 rounded-md text-xs font-semibold capitalize transition-colors ${
              statusFilter === st
                ? 'bg-white text-slate-900 shadow-sm'
                : 'text-slate-600 hover:text-slate-900'
            }`}
          >
            {st.replace('_', ' ')}
          </button>
        ))}
      </div>

      {/* Work Orders List */}
      <div className="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
        {loading ? (
          <div className="p-8 flex justify-center">
            <Loader2 className="w-6 h-6 animate-spin text-amber-500" />
          </div>
        ) : workOrders.length === 0 ? (
          <div className="p-8 text-center text-sm text-slate-500">
            No work orders found.
          </div>
        ) : (
          <div className="divide-y divide-slate-100">
            {workOrders.map((wo) => {
              const ast = assetMap.get(wo.asset_id);
              return (
                <div
                  key={wo.id}
                  onClick={() => openDetail(wo)}
                  className="p-4 sm:p-5 hover:bg-slate-50 cursor-pointer flex flex-col sm:flex-row sm:items-center justify-between gap-3 transition-colors"
                >
                  <div className="space-y-1">
                    <div className="flex items-center gap-2">
                      <span className="font-mono text-xs font-bold bg-slate-100 px-2 py-0.5 rounded text-slate-800">
                        {ast?.asset_code || 'ASSET'}
                      </span>
                      <span
                        className={`text-xs font-semibold uppercase px-2 py-0.5 rounded ${
                          priorityColors[wo.priority]
                        }`}
                      >
                        {wo.priority}
                      </span>
                      {wo.downtime_event_id && (
                        <span className="text-[11px] font-semibold bg-red-50 text-red-700 px-2 py-0.5 rounded">
                          Linked to Downtime
                        </span>
                      )}
                    </div>
                    <h4 className="font-semibold text-slate-900">{wo.title}</h4>
                    <p className="text-sm text-slate-500 line-clamp-1">{wo.description}</p>
                  </div>
                  <div className="flex items-center gap-3 shrink-0">
                    <span
                      className={`text-xs font-semibold uppercase px-2.5 py-1 rounded-full ${
                        wo.status === 'completed'
                          ? 'bg-emerald-100 text-emerald-800'
                          : wo.status === 'in_progress'
                          ? 'bg-blue-100 text-blue-800'
                          : wo.status === 'on_hold'
                          ? 'bg-amber-100 text-amber-800'
                          : 'bg-slate-100 text-slate-700'
                      }`}
                    >
                      {wo.status.replace('_', ' ')}
                    </span>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>

      {/* Create Work Order Modal */}
      {showCreate && (
        <div className="fixed inset-0 bg-slate-900/60 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-2xl shadow-xl w-full max-w-lg overflow-hidden">
            <div className="px-6 py-4 border-b border-slate-200 flex items-center justify-between">
              <h3 className="font-bold text-slate-900 flex items-center gap-2">
                <Wrench className="w-4 h-4 text-amber-500" /> New Work Order
              </h3>
              <button onClick={() => setShowCreate(false)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>
            <form onSubmit={handleCreate} className="p-6 space-y-4">
              {createError && (
                <div className="bg-red-50 border border-red-200 text-red-700 px-3 py-2 rounded-lg text-sm">
                  {createError}
                </div>
              )}
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Asset</label>
                <select
                  required
                  value={assetId}
                  onChange={(e) => setAssetId(e.target.value)}
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                >
                  {assets.map((a) => (
                    <option key={a.id} value={a.id}>
                      {a.asset_code} — {a.name}
                    </option>
                  ))}
                </select>
              </div>
              {openDowntimes.length > 0 && (
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">
                    Link Open Downtime Event (Optional)
                  </label>
                  <select
                    value={downtimeId}
                    onChange={(e) => setDowntimeId(e.target.value)}
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                  >
                    <option value="">None</option>
                    {openDowntimes.map((d) => (
                      <option key={d.id} value={d.id}>
                        {assetMap.get(d.asset_id)?.asset_code} — {d.category}: {d.description.slice(0, 40)}
                      </option>
                    ))}
                  </select>
                </div>
              )}
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Title</label>
                <input
                  type="text"
                  required
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                  placeholder="Replace hydraulic seal on Press 01"
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                />
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Priority</label>
                <select
                  value={priority}
                  onChange={(e) => setPriority(e.target.value as WorkOrderPriority)}
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                >
                  <option value="low">Low</option>
                  <option value="normal">Normal</option>
                  <option value="high">High</option>
                  <option value="critical">Critical</option>
                </select>
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Description</label>
                <textarea
                  required
                  rows={3}
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder="Detailed instructions for technician..."
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                />
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setShowCreate(false)}
                  className="px-4 py-2 text-sm font-semibold text-slate-600 hover:text-slate-800"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={submitting}
                  className="bg-slate-900 hover:bg-slate-800 text-white px-5 py-2 rounded-lg text-sm font-semibold disabled:opacity-50"
                >
                  {submitting ? 'Creating...' : 'Create Work Order'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Detail & Execution Modal */}
      {selectedWO && (
        <div className="fixed inset-0 bg-slate-900/60 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-2xl shadow-xl w-full max-w-2xl max-h-[90vh] flex flex-col overflow-hidden">
            <div className="px-6 py-4 border-b border-slate-200 flex items-center justify-between shrink-0">
              <div>
                <span className="font-mono text-xs font-bold text-slate-500">
                  {assetMap.get(selectedWO.asset_id)?.asset_code}
                </span>
                <h3 className="font-bold text-lg text-slate-900">{selectedWO.title}</h3>
              </div>
              <button onClick={() => setSelectedWO(null)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>

            <div className="p-6 overflow-y-auto space-y-6">
              {detailError && (
                <div className="bg-red-50 border border-red-200 text-red-700 px-3 py-2 rounded-lg text-sm">
                  {detailError}
                </div>
              )}

              <div>
                <p className="text-sm text-slate-700">{selectedWO.description}</p>
                <div className="mt-3 flex flex-wrap items-center gap-2">
                  <span className="text-xs font-semibold text-slate-500">Status:</span>
                  <span className="text-xs font-bold uppercase px-2.5 py-1 rounded-full bg-slate-100 text-slate-800">
                    {selectedWO.status.replace('_', ' ')}
                  </span>
                  {selectedWO.status === 'open' && (
                    <button
                      onClick={() => handleStatusChange('in_progress')}
                      className="text-xs font-semibold bg-blue-600 hover:bg-blue-700 text-white px-3 py-1 rounded-lg"
                    >
                      Start Work
                    </button>
                  )}
                  {selectedWO.status === 'in_progress' && (
                    <button
                      onClick={() => handleStatusChange('on_hold')}
                      className="text-xs font-semibold bg-amber-500 hover:bg-amber-600 text-slate-950 px-3 py-1 rounded-lg"
                    >
                      Put On Hold
                    </button>
                  )}
                  {selectedWO.status === 'on_hold' && (
                    <button
                      onClick={() => handleStatusChange('in_progress')}
                      className="text-xs font-semibold bg-blue-600 hover:bg-blue-700 text-white px-3 py-1 rounded-lg"
                    >
                      Resume Work
                    </button>
                  )}
                </div>
              </div>

              {/* Completion Info or Form */}
              {selectedWO.status === 'completed' ? (
                <div className="bg-emerald-50 border border-emerald-200 rounded-xl p-4">
                  <h4 className="text-xs font-bold uppercase text-emerald-800 flex items-center gap-1.5">
                    <CheckCircle2 className="w-4 h-4" /> Resolution Summary
                  </h4>
                  <p className="text-sm text-emerald-900 mt-1">{selectedWO.resolution_summary}</p>
                </div>
              ) : selectedWO.status === 'in_progress' ? (
                <form onSubmit={handleComplete} className="bg-slate-50 border border-slate-200 rounded-xl p-4 space-y-3">
                  <h4 className="text-xs font-bold uppercase text-slate-700">
                    Complete Work Order
                  </h4>
                  <textarea
                    required
                    rows={2}
                    value={resolutionSummary}
                    onChange={(e) => setResolutionSummary(e.target.value)}
                    placeholder="Enter required resolution summary (root cause & fix verified)..."
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white"
                  />
                  <button
                    type="submit"
                    className="bg-emerald-600 hover:bg-emerald-700 text-white px-4 py-2 rounded-lg text-xs font-semibold"
                  >
                    Mark Completed
                  </button>
                </form>
              ) : (
                selectedWO.status !== 'cancelled' && (
                  <p className="text-xs text-slate-500 bg-slate-50 border border-slate-200 rounded-xl p-3">
                    Move this work order to <span className="font-semibold">In Progress</span> before completing it.
                  </p>
                )
              )}

              {/* Technician Notes */}
              <div className="space-y-3">
                <h4 className="text-xs font-bold uppercase text-slate-500">Technician Notes</h4>
                {notes.length === 0 ? (
                  <p className="text-xs text-slate-400">No notes added yet.</p>
                ) : (
                  <div className="space-y-2">
                    {notes.map((n) => (
                      <div key={n.id} className="bg-slate-50 border border-slate-100 rounded-lg p-3">
                        <p className="text-sm text-slate-800">{n.note}</p>
                        <p className="text-[11px] text-slate-400 mt-1">
                          {new Date(n.created_at).toLocaleString()}
                        </p>
                      </div>
                    ))}
                  </div>
                )}

                {selectedWO.status !== 'completed' && selectedWO.status !== 'cancelled' && (
                  <form onSubmit={handleAddNote} className="flex gap-2 pt-2">
                    <input
                      type="text"
                      value={newNote}
                      onChange={(e) => setNewNote(e.target.value)}
                      placeholder="Add technician progress note..."
                      className="flex-1 px-3 py-2 border border-slate-300 rounded-lg text-sm"
                    />
                    <button
                      type="submit"
                      className="inline-flex items-center gap-1.5 bg-slate-900 hover:bg-slate-800 text-white px-4 py-2 rounded-lg text-xs font-semibold"
                    >
                      <MessageSquarePlus className="w-4 h-4" />
                      Add
                    </button>
                  </form>
                )}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
