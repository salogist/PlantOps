import React, { useEffect, useState } from 'react';
import { BarChart3, Download, Loader2 } from 'lucide-react';
import { api, getStoredToken } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { CategoryBreakdown, DowntimeSummary, WorkOrderMetrics } from '../types/api';

export const AnalyticsPage: React.FC = () => {
  const { activeFacility } = useAuth();
  const [summary, setSummary] = useState<DowntimeSummary | null>(null);
  const [categories, setCategories] = useState<CategoryBreakdown[]>([]);
  const [woMetrics, setWoMetrics] = useState<WorkOrderMetrics | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!activeFacility) return;
    let cancelled = false;
    setLoading(true);

    Promise.all([
      api.analytics.downtimeSummary(activeFacility.id).catch(() => null),
      api.analytics.byCategory(activeFacility.id).catch(() => ({ items: [] })),
      api.analytics.workOrders(activeFacility.id).catch(() => null),
    ]).then(([sum, cat, wo]) => {
      if (cancelled) return;
      setSummary(sum);
      setCategories(cat.items || []);
      setWoMetrics(wo);
      setLoading(false);
    });

    return () => {
      cancelled = true;
    };
  }, [activeFacility]);

  const handleExportCsv = async () => {
    if (!activeFacility) return;
    const token = getStoredToken();
    const res = await fetch(api.analytics.exportCsvUrl(activeFacility.id), {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      credentials: 'include',
    });
    if (!res.ok) {
      alert('Failed to export CSV');
      return;
    }
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `plantops-${activeFacility.code}-downtime.csv`;
    a.click();
    URL.revokeObjectURL(url);
  };

  if (!activeFacility) return null;

  const maxMinutes = Math.max(1, ...categories.map((c) => c.total_minutes));

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h2 className="text-2xl font-bold text-slate-900">Operational Analytics</h2>
          <p className="text-sm text-slate-500">
            MTTR, downtime distribution, and maintenance performance for {activeFacility.name}.
          </p>
        </div>
        <button
          onClick={handleExportCsv}
          className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white px-4 py-2 rounded-lg text-sm font-semibold shadow-sm"
        >
          <Download className="w-4 h-4" />
          Export CSV Report
        </button>
      </div>

      {loading ? (
        <div className="p-8 flex justify-center">
          <Loader2 className="w-6 h-6 animate-spin text-amber-500" />
        </div>
      ) : (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <div className="bg-white p-5 rounded-xl border border-slate-200 shadow-sm">
              <p className="text-xs font-semibold uppercase text-slate-500">Total Downtime Events</p>
              <p className="text-3xl font-bold text-slate-900 mt-2">{summary?.total_events ?? 0}</p>
            </div>
            <div className="bg-white p-5 rounded-xl border border-slate-200 shadow-sm">
              <p className="text-xs font-semibold uppercase text-slate-500">Total Downtime Duration</p>
              <p className="text-3xl font-bold text-slate-900 mt-2">
                {summary ? `${Math.round(summary.total_downtime_minutes)} min` : '0 min'}
              </p>
            </div>
            <div className="bg-white p-5 rounded-xl border border-slate-200 shadow-sm">
              <p className="text-xs font-semibold uppercase text-slate-500">MTTR</p>
              <p className="text-3xl font-bold text-slate-900 mt-2">
                {summary ? `${Math.round(summary.mttr_minutes)} min` : '0 min'}
              </p>
            </div>
            <div className="bg-white p-5 rounded-xl border border-slate-200 shadow-sm">
              <p className="text-xs font-semibold uppercase text-slate-500">Completed Work Orders</p>
              <p className="text-3xl font-bold text-slate-900 mt-2">
                {woMetrics?.completed_count ?? 0} / {woMetrics?.total_work_orders ?? 0}
              </p>
            </div>
          </div>

          <div className="bg-white rounded-xl border border-slate-200 shadow-sm p-6">
            <h3 className="font-bold text-slate-900 mb-4 flex items-center gap-2">
              <BarChart3 className="w-4 h-4 text-amber-500" />
              Downtime by Category
            </h3>
            {categories.length === 0 ? (
              <p className="text-sm text-slate-400">No downtime data recorded yet.</p>
            ) : (
              <div className="space-y-4">
                {categories.map((cat) => {
                  const pct = Math.round((cat.total_minutes / maxMinutes) * 100);
                  return (
                    <div key={cat.category} className="space-y-1">
                      <div className="flex justify-between text-sm">
                        <span className="font-semibold capitalize text-slate-800">
                          {cat.category.replace('_', ' ')} ({cat.event_count} events)
                        </span>
                        <span className="font-mono text-slate-600">
                          {Math.round(cat.total_minutes)} min
                        </span>
                      </div>
                      <div className="w-full bg-slate-100 h-3 rounded-full overflow-hidden">
                        <div
                          className="bg-amber-500 h-full rounded-full transition-all"
                          style={{ width: `${pct}%` }}
                        />
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </>
      )}
    </div>
  );
};
