import React, { useCallback, useEffect, useState } from 'react';
import {
  AlertTriangle,
  CheckCircle2,
  Clock,
  Cpu,
  Plus,
  Wrench,
  ArrowRight,
  Loader2,
  Radio,
} from 'lucide-react';
import { api, getStoredToken } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { Asset, DowntimeEvent, DowntimeSummary, WorkOrder } from '../types/api';
import type { NavTab } from '../components/Layout';

interface DashboardPageProps {
  onNavigate: (tab: NavTab) => void;
}

export const DashboardPage: React.FC<DashboardPageProps> = ({ onNavigate }) => {
  const { activeFacility } = useAuth();
  const [loading, setLoading] = useState(true);
  const [summary, setSummary] = useState<DowntimeSummary | null>(null);
  const [assets, setAssets] = useState<Asset[]>([]);
  const [openDowntimes, setOpenDowntimes] = useState<DowntimeEvent[]>([]);
  const [workOrders, setWorkOrders] = useState<WorkOrder[]>([]);
  const [liveConnected, setLiveConnected] = useState(false);

  const loadDashboard = useCallback(async () => {
    if (!activeFacility) return;
    const [sum, ast, dt, wo] = await Promise.all([
      api.analytics.downtimeSummary(activeFacility.id).catch(() => null),
      api.assets.list(activeFacility.id).catch(() => ({ items: [] })),
      api.downtime.list(activeFacility.id, 'open').catch(() => ({ items: [] })),
      api.workOrders.list(activeFacility.id).catch(() => ({ items: [] })),
    ]);
    setSummary(sum);
    setAssets(ast.items || []);
    setOpenDowntimes(dt.items || []);
    setWorkOrders(wo.items || []);
    setLoading(false);
  }, [activeFacility]);

  useEffect(() => {
    if (!activeFacility) return;
    setLoading(true);
    loadDashboard();

    const controller = new AbortController();
    const token = getStoredToken();

    (async () => {
      try {
        const res = await fetch(`/api/v1/facilities/${activeFacility.id}/events/stream`, {
          headers: token ? { Authorization: `Bearer ${token}` } : {},
          credentials: 'include',
          signal: controller.signal,
        });
        if (!res.ok || !res.body) return;
        setLiveConnected(true);
        const reader = res.body.getReader();
        const decoder = new TextDecoder();
        let buffer = '';
        while (true) {
          const { value, done } = await reader.read();
          if (done) break;
          buffer += decoder.decode(value, { stream: true });
          const blocks = buffer.split('\n\n');
          buffer = blocks.pop() || '';
          for (const blk of blocks) {
            if (blk.includes('event: downtime.')) {
              loadDashboard();
            }
          }
        }
      } catch {
        // Ignore abort / disconnect
      } finally {
        setLiveConnected(false);
      }
    })();

    return () => {
      controller.abort();
    };
  }, [activeFacility, loadDashboard]);

  if (!activeFacility) {
    return (
      <div className="bg-white rounded-xl border border-slate-200 p-8 text-center text-slate-500">
        Select or create a facility to view operations.
      </div>
    );
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-amber-500" />
      </div>
    );
  }

  const assetMap = new Map(assets.map((a) => [a.id, a]));
  const activeWorkOrders = workOrders.filter(
    (w) => w.status === 'open' || w.status === 'in_progress' || w.status === 'on_hold'
  );

  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <div className="flex items-center gap-3">
            <h2 className="text-2xl font-bold text-slate-900">{activeFacility.name}</h2>
            {liveConnected && (
              <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-emerald-700 bg-emerald-50 border border-emerald-200 px-2.5 py-0.5 rounded-full">
                <Radio className="w-3.5 h-3.5 animate-pulse" /> Live Feed
              </span>
            )}
          </div>
          <p className="text-sm text-slate-500">
            Code: <span className="font-mono font-medium">{activeFacility.code}</span> • Time Zone:{' '}
            {activeFacility.time_zone}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            onClick={() => onNavigate('downtime')}
            className="inline-flex items-center gap-2 bg-red-600 hover:bg-red-700 text-white px-4 py-2 rounded-lg text-sm font-semibold shadow-sm transition-colors"
          >
            <AlertTriangle className="w-4 h-4" />
            Report Downtime
          </button>
          <button
            onClick={() => onNavigate('workorders')}
            className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white px-4 py-2 rounded-lg text-sm font-semibold shadow-sm transition-colors"
          >
            <Plus className="w-4 h-4" />
            New Work Order
          </button>
        </div>
      </div>

      {/* Live Status Banner */}
      {openDowntimes.length > 0 ? (
        <div className="bg-red-50 border border-red-200 rounded-xl p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="flex items-start gap-3">
            <div className="bg-red-600 text-white p-2 rounded-lg shrink-0">
              <AlertTriangle className="w-5 h-5" />
            </div>
            <div>
              <h3 className="font-semibold text-red-900">
                {openDowntimes.length} Active Downtime {openDowntimes.length === 1 ? 'Event' : 'Events'}
              </h3>
              <p className="text-sm text-red-700">
                Assets currently offline:{' '}
                {openDowntimes
                  .map((d) => assetMap.get(d.asset_id)?.asset_code || 'Asset')
                  .join(', ')}
              </p>
            </div>
          </div>
          <button
            onClick={() => onNavigate('downtime')}
            className="inline-flex items-center gap-1.5 text-sm font-semibold text-red-700 hover:text-red-900 shrink-0"
          >
            Resolve Events <ArrowRight className="w-4 h-4" />
          </button>
        </div>
      ) : (
        <div className="bg-emerald-50 border border-emerald-200 rounded-xl p-4 flex items-center gap-3">
          <CheckCircle2 className="w-5 h-5 text-emerald-600 shrink-0" />
          <p className="text-sm font-medium text-emerald-900">
            All monitored assets are currently operational. Zero active downtime events.
          </p>
        </div>
      )}

      {/* KPI Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-white p-5 rounded-xl border border-slate-200 shadow-sm">
          <div className="flex items-center justify-between text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <span>Open Downtimes</span>
            <AlertTriangle className="w-4 h-4 text-red-500" />
          </div>
          <p className="text-3xl font-bold text-slate-900 mt-2">{openDowntimes.length}</p>
          <p className="text-xs text-slate-500 mt-1">
            {summary?.resolved_events ?? 0} resolved historically
          </p>
        </div>

        <div className="bg-white p-5 rounded-xl border border-slate-200 shadow-sm">
          <div className="flex items-center justify-between text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <span>Active Work Orders</span>
            <Wrench className="w-4 h-4 text-amber-500" />
          </div>
          <p className="text-3xl font-bold text-slate-900 mt-2">{activeWorkOrders.length}</p>
          <p className="text-xs text-slate-500 mt-1">
            {workOrders.filter((w) => w.status === 'in_progress').length} currently in progress
          </p>
        </div>

        <div className="bg-white p-5 rounded-xl border border-slate-200 shadow-sm">
          <div className="flex items-center justify-between text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <span>MTTR (Mean Time to Repair)</span>
            <Clock className="w-4 h-4 text-blue-500" />
          </div>
          <p className="text-3xl font-bold text-slate-900 mt-2">
            {summary ? `${Math.round(summary.mttr_minutes)}m` : '0m'}
          </p>
          <p className="text-xs text-slate-500 mt-1">
            Total: {summary ? `${Math.round(summary.total_downtime_minutes)}m` : '0m'}
          </p>
        </div>

        <div className="bg-white p-5 rounded-xl border border-slate-200 shadow-sm">
          <div className="flex items-center justify-between text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <span>Registered Assets</span>
            <Cpu className="w-4 h-4 text-emerald-500" />
          </div>
          <p className="text-3xl font-bold text-slate-900 mt-2">
            {assets.filter((a) => a.status === 'active').length}
          </p>
          <p className="text-xs text-slate-500 mt-1">{assets.length} total in registry</p>
        </div>
      </div>

      {/* Two-column activity preview */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Open Downtime List */}
        <div className="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
          <div className="px-5 py-4 border-b border-slate-100 flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Active Downtime Events</h3>
            <button
              onClick={() => onNavigate('downtime')}
              className="text-xs font-semibold text-amber-600 hover:text-amber-700"
            >
              View All
            </button>
          </div>
          {openDowntimes.length === 0 ? (
            <div className="p-6 text-center text-sm text-slate-500">
              No open downtime events right now.
            </div>
          ) : (
            <div className="divide-y divide-slate-100">
              {openDowntimes.slice(0, 5).map((dt) => {
                const ast = assetMap.get(dt.asset_id);
                return (
                  <div key={dt.id} className="p-4 flex items-start justify-between gap-3">
                    <div>
                      <div className="flex items-center gap-2">
                        <span className="font-mono text-xs font-bold bg-slate-100 px-2 py-0.5 rounded text-slate-800">
                          {ast?.asset_code || 'ASSET'}
                        </span>
                        <span className="text-xs font-semibold uppercase text-red-600 bg-red-50 px-2 py-0.5 rounded">
                          {dt.category.replace('_', ' ')}
                        </span>
                      </div>
                      <p className="text-sm text-slate-800 mt-1">{dt.description}</p>
                      <p className="text-xs text-slate-400 mt-1">
                        Started: {new Date(dt.started_at).toLocaleString()}
                      </p>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>

        {/* Active Work Orders */}
        <div className="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
          <div className="px-5 py-4 border-b border-slate-100 flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Active Work Orders</h3>
            <button
              onClick={() => onNavigate('workorders')}
              className="text-xs font-semibold text-amber-600 hover:text-amber-700"
            >
              Manage All
            </button>
          </div>
          {activeWorkOrders.length === 0 ? (
            <div className="p-6 text-center text-sm text-slate-500">
              No active work orders in queue.
            </div>
          ) : (
            <div className="divide-y divide-slate-100">
              {activeWorkOrders.slice(0, 5).map((wo) => {
                const ast = assetMap.get(wo.asset_id);
                return (
                  <div key={wo.id} className="p-4 flex items-center justify-between gap-3">
                    <div className="min-w-0">
                      <p className="text-sm font-semibold text-slate-900 truncate">{wo.title}</p>
                      <p className="text-xs text-slate-500 mt-0.5">
                        {ast?.asset_code || 'Asset'} • Priority:{' '}
                        <span className="uppercase font-semibold">{wo.priority}</span>
                      </p>
                    </div>
                    <span
                      className={`shrink-0 text-xs font-semibold px-2.5 py-1 rounded-full ${
                        wo.status === 'in_progress'
                          ? 'bg-blue-100 text-blue-800'
                          : wo.status === 'on_hold'
                          ? 'bg-amber-100 text-amber-800'
                          : 'bg-slate-100 text-slate-700'
                      }`}
                    >
                      {wo.status.replace('_', ' ')}
                    </span>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
