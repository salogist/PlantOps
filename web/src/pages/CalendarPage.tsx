import React, { useCallback, useEffect, useState } from 'react';
import { Clock, Loader2, Plus, Trash2, Zap } from 'lucide-react';
import { api, ApiError } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { EnergyAvailabilityWindow, FacilityShift } from '../types/api';

export const CalendarPage: React.FC = () => {
  const { activeFacility } = useAuth();
  const [shifts, setShifts] = useState<FacilityShift[]>([]);
  const [windows, setWindows] = useState<EnergyAvailabilityWindow[]>([]);
  const [loading, setLoading] = useState(true);

  // Shift Form
  const [shiftName, setShiftName] = useState('');
  const [shiftStart, setShiftStart] = useState('06:00');
  const [shiftEnd, setShiftEnd] = useState('14:00');
  const [shiftError, setShiftError] = useState<string | null>(null);

  // Energy Window Form
  const [winType, setWinType] = useState<EnergyAvailabilityWindow['window_type']>('planned_outage');
  const [winStart, setWinStart] = useState('');
  const [winEnd, setWinEnd] = useState('');
  const [winDesc, setWinDesc] = useState('');
  const [winSource, setWinSource] = useState('');
  const [winError, setWinError] = useState<string | null>(null);

  const loadData = useCallback(async () => {
    if (!activeFacility) return;
    setLoading(true);
    try {
      const [shRes, enRes] = await Promise.all([
        api.scheduling.listShifts(activeFacility.id),
        api.scheduling.listEnergyWindows(activeFacility.id),
      ]);
      setShifts(shRes);
      setWindows(enRes);
    } finally {
      setLoading(false);
    }
  }, [activeFacility]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleAddShift = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeFacility) return;
    setShiftError(null);
    try {
      await api.scheduling.createShift(activeFacility.id, {
        name: shiftName,
        starts_at_local: shiftStart,
        ends_at_local: shiftEnd,
        time_zone: activeFacility.time_zone,
      });
      setShiftName('');
      await loadData();
    } catch (err) {
      setShiftError(err instanceof ApiError ? err.detail || err.message : 'Failed to create shift');
    }
  };

  const handleAddWindow = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeFacility) return;
    setWinError(null);
    try {
      await api.scheduling.createEnergyWindow(activeFacility.id, {
        window_type: winType,
        starts_at: new Date(winStart).toISOString(),
        ends_at: new Date(winEnd).toISOString(),
        description: winDesc,
        source: winSource,
      });
      setWinDesc('');
      setWinSource('');
      await loadData();
    } catch (err) {
      setWinError(err instanceof ApiError ? err.detail || err.message : 'Failed to create energy window');
    }
  };

  const handleDeleteWindow = async (id: string) => {
    if (!activeFacility) return;
    try {
      await api.scheduling.deleteEnergyWindow(activeFacility.id, id);
      await loadData();
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to delete window');
    }
  };

  if (!activeFacility) return null;

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-slate-900">Shifts & Energy Availability</h2>
        <p className="text-sm text-slate-500">
          Configure facility shift schedules (including cross-midnight shifts) and utility outage windows.
        </p>
      </div>

      {loading ? (
        <div className="p-8 flex justify-center">
          <Loader2 className="w-6 h-6 animate-spin text-amber-500" />
        </div>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* Facility Shifts */}
          <div className="bg-white rounded-xl border border-slate-200 shadow-sm p-5 space-y-5">
            <h3 className="font-bold text-slate-900 flex items-center gap-2">
              <Clock className="w-4 h-4 text-blue-500" />
              Facility Shifts ({activeFacility.time_zone})
            </h3>

            <form onSubmit={handleAddShift} className="bg-slate-50 p-4 rounded-xl border border-slate-200 space-y-3">
              {shiftError && (
                <p className="text-xs text-red-600 font-medium">{shiftError}</p>
              )}
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Shift Name</label>
                <input
                  type="text"
                  required
                  value={shiftName}
                  onChange={(e) => setShiftName(e.target.value)}
                  placeholder="Night Shift"
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">Start (Local)</label>
                  <input
                    type="time"
                    required
                    value={shiftStart}
                    onChange={(e) => setShiftStart(e.target.value)}
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">End (Local)</label>
                  <input
                    type="time"
                    required
                    value={shiftEnd}
                    onChange={(e) => setShiftEnd(e.target.value)}
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white"
                  />
                </div>
              </div>
              <button
                type="submit"
                className="inline-flex items-center gap-1.5 bg-slate-900 text-white px-4 py-2 rounded-lg text-xs font-semibold"
              >
                <Plus className="w-3.5 h-3.5" /> Add Shift
              </button>
            </form>

            <div className="divide-y divide-slate-100">
              {shifts.length === 0 ? (
                <p className="text-sm text-slate-400 py-4 text-center">No shifts configured.</p>
              ) : (
                shifts.map((s) => (
                  <div key={s.id} className="py-3 flex items-center justify-between">
                    <div>
                      <p className="font-semibold text-sm text-slate-900">{s.name}</p>
                      <p className="text-xs text-slate-500">
                        {s.starts_at_local} → {s.ends_at_local}{' '}
                        {s.ends_at_local < s.starts_at_local && (
                          <span className="text-amber-600 font-semibold">(Cross-midnight)</span>
                        )}
                      </p>
                    </div>
                    <span className="text-xs font-mono text-slate-400">{s.time_zone}</span>
                  </div>
                ))
              )}
            </div>
          </div>

          {/* Energy Windows */}
          <div className="bg-white rounded-xl border border-slate-200 shadow-sm p-5 space-y-5">
            <h3 className="font-bold text-slate-900 flex items-center gap-2">
              <Zap className="w-4 h-4 text-amber-500" />
              Energy Availability Windows
            </h3>

            <form onSubmit={handleAddWindow} className="bg-slate-50 p-4 rounded-xl border border-slate-200 space-y-3">
              {winError && <p className="text-xs text-red-600 font-medium">{winError}</p>}
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Window Type</label>
                <select
                  value={winType}
                  onChange={(e) => setWinType(e.target.value as any)}
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white"
                >
                  <option value="planned_outage">Planned Outage</option>
                  <option value="unplanned_outage">Unplanned Outage</option>
                  <option value="limited_supply">Limited Supply</option>
                  <option value="normal_availability">Normal Availability</option>
                </select>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">Starts At</label>
                  <input
                    type="datetime-local"
                    required
                    value={winStart}
                    onChange={(e) => setWinStart(e.target.value)}
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-xs bg-white"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">Ends At</label>
                  <input
                    type="datetime-local"
                    required
                    value={winEnd}
                    onChange={(e) => setWinEnd(e.target.value)}
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-xs bg-white"
                  />
                </div>
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Description</label>
                <input
                  type="text"
                  required
                  value={winDesc}
                  onChange={(e) => setWinDesc(e.target.value)}
                  placeholder="Grid substation maintenance"
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white"
                />
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Source</label>
                <input
                  type="text"
                  value={winSource}
                  onChange={(e) => setWinSource(e.target.value)}
                  placeholder="Regional Utility Notice"
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white"
                />
              </div>
              <button
                type="submit"
                className="inline-flex items-center gap-1.5 bg-slate-900 text-white px-4 py-2 rounded-lg text-xs font-semibold"
              >
                <Plus className="w-3.5 h-3.5" /> Add Energy Window
              </button>
            </form>

            <div className="divide-y divide-slate-100">
              {windows.length === 0 ? (
                <p className="text-sm text-slate-400 py-4 text-center">No energy windows logged.</p>
              ) : (
                windows.map((w) => (
                  <div key={w.id} className="py-3 flex items-start justify-between gap-2">
                    <div>
                      <span className="text-[11px] font-bold uppercase px-2 py-0.5 rounded bg-amber-100 text-amber-800">
                        {w.window_type.replace('_', ' ')}
                      </span>
                      <p className="text-sm font-medium text-slate-900 mt-1">{w.description}</p>
                      <p className="text-xs text-slate-500 mt-0.5">
                        {new Date(w.starts_at).toLocaleString()} → {new Date(w.ends_at).toLocaleString()}
                      </p>
                    </div>
                    <button
                      onClick={() => handleDeleteWindow(w.id)}
                      className="text-slate-400 hover:text-red-600 p-1"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>
                ))
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
