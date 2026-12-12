import React, { useCallback, useEffect, useState } from 'react';
import { Activity, Loader2, Shield, UserPlus, Users, FileText } from 'lucide-react';
import { api, ApiError } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type {
  AuditLogEntry,
  Membership,
  OrganizationMember,
  OutboxEventEntry,
} from '../types/api';

type AdminSubTab = 'members' | 'audit' | 'outbox';

export const AdminPage: React.FC = () => {
  const { activeOrg } = useAuth();
  const [subTab, setSubTab] = useState<AdminSubTab>('members');
  const [members, setMembers] = useState<OrganizationMember[]>([]);
  const [auditLogs, setAuditLogs] = useState<AuditLogEntry[]>([]);
  const [outboxEvents, setOutboxEvents] = useState<OutboxEventEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Add Member form
  const [email, setEmail] = useState('');
  const [fullName, setFullName] = useState('');
  const [role, setRole] = useState<Membership['role']>('technician');
  const [submitting, setSubmitting] = useState(false);

  const loadData = useCallback(async () => {
    if (!activeOrg) return;
    setLoading(true);
    setError(null);
    try {
      if (subTab === 'members') {
        setMembers(await api.organizations.listMembers(activeOrg.id));
      } else if (subTab === 'audit') {
        setAuditLogs(await api.organizations.listAuditLogs(activeOrg.id));
      } else {
        setOutboxEvents(await api.organizations.listOutboxEvents(activeOrg.id));
      }
    } catch (err) {
      setError(err instanceof ApiError ? err.detail || err.message : 'Failed to load admin data');
    } finally {
      setLoading(false);
    }
  }, [activeOrg, subTab]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleAddMember = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeOrg) return;
    setError(null);
    setSubmitting(true);
    try {
      await api.organizations.addMember(activeOrg.id, {
        email,
        full_name: fullName,
        role,
      });
      setEmail('');
      setFullName('');
      await loadData();
    } catch (err) {
      setError(err instanceof ApiError ? err.detail || err.message : 'Failed to add member');
    } finally {
      setSubmitting(false);
    }
  };

  if (!activeOrg) return null;

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold text-slate-900">Organization Admin, Audit & Outbox</h2>
        <p className="text-sm text-slate-500">
          Manage RBAC team roles, inspect immutable audit logs, and monitor asynchronous outbox delivery.
        </p>
      </div>

      {/* Sub-tabs */}
      <div className="flex flex-wrap gap-2 border-b border-slate-200 pb-3">
        <button
          onClick={() => setSubTab('members')}
          className={`inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold transition-colors ${
            subTab === 'members'
              ? 'bg-slate-900 text-white'
              : 'bg-white border border-slate-200 text-slate-700 hover:bg-slate-50'
          }`}
        >
          <Users className="w-4 h-4" /> Team & RBAC
        </button>
        <button
          onClick={() => setSubTab('audit')}
          className={`inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold transition-colors ${
            subTab === 'audit'
              ? 'bg-slate-900 text-white'
              : 'bg-white border border-slate-200 text-slate-700 hover:bg-slate-50'
          }`}
        >
          <FileText className="w-4 h-4" /> Audit Trail
        </button>
        <button
          onClick={() => setSubTab('outbox')}
          className={`inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold transition-colors ${
            subTab === 'outbox'
              ? 'bg-slate-900 text-white'
              : 'bg-white border border-slate-200 text-slate-700 hover:bg-slate-50'
          }`}
        >
          <Activity className="w-4 h-4" /> Outbox & DLQ
        </button>
      </div>

      {error && (
        <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-xl text-sm">
          {error}
        </div>
      )}

      {loading ? (
        <div className="p-8 flex justify-center">
          <Loader2 className="w-6 h-6 animate-spin text-amber-500" />
        </div>
      ) : subTab === 'members' ? (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <form
            onSubmit={handleAddMember}
            className="bg-white rounded-xl border border-slate-200 shadow-sm p-5 space-y-4 h-fit"
          >
            <h3 className="font-bold text-slate-900 flex items-center gap-2">
              <UserPlus className="w-4 h-4 text-amber-500" /> Add Organization Member
            </h3>
            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">Full Name</label>
              <input
                type="text"
                required
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                placeholder="Reza Technician"
                className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">Email</label>
              <input
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="tech@plantops.local"
                className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">Role</label>
              <select
                value={role}
                onChange={(e) => setRole(e.target.value as Membership['role'])}
                className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
              >
                <option value="administrator">Administrator</option>
                <option value="maintenance_manager">Maintenance Manager</option>
                <option value="technician">Technician</option>
                <option value="operator">Operator</option>
                <option value="viewer">Viewer</option>
              </select>
            </div>
            <button
              type="submit"
              disabled={submitting}
              className="w-full bg-slate-900 hover:bg-slate-800 text-white py-2.5 rounded-lg text-sm font-semibold disabled:opacity-50"
            >
              {submitting ? 'Adding...' : 'Add Member'}
            </button>
          </form>

          <div className="lg:col-span-2 bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
            <div className="px-5 py-4 border-b border-slate-200">
              <h3 className="font-semibold text-slate-900">Members ({members.length})</h3>
            </div>
            <div className="divide-y divide-slate-100">
              {members.map((m) => (
                <div key={m.id} className="p-4 flex items-center justify-between gap-3">
                  <div>
                    <p className="font-semibold text-sm text-slate-900">{m.full_name}</p>
                    <p className="text-xs text-slate-500">{m.email}</p>
                  </div>
                  <div className="flex items-center gap-2">
                    <span className="inline-flex items-center gap-1 text-xs font-semibold uppercase px-2.5 py-1 rounded-full bg-amber-100 text-amber-800">
                      <Shield className="w-3 h-3" /> {m.role.replace('_', ' ')}
                    </span>
                    <span className="text-xs font-semibold uppercase px-2 py-0.5 rounded bg-emerald-50 text-emerald-700">
                      {m.status}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      ) : subTab === 'audit' ? (
        <div className="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse text-sm">
              <thead>
                <tr className="bg-slate-50 text-xs font-semibold uppercase text-slate-500 border-b border-slate-200">
                  <th className="py-3 px-4">Time</th>
                  <th className="py-3 px-4">Actor</th>
                  <th className="py-3 px-4">Action</th>
                  <th className="py-3 px-4">Entity</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {auditLogs.map((l) => (
                  <tr key={l.id} className="hover:bg-slate-50">
                    <td className="py-3 px-4 text-xs text-slate-500 whitespace-nowrap">
                      {new Date(l.occurred_at).toLocaleString()}
                    </td>
                    <td className="py-3 px-4">
                      <p className="font-medium text-slate-900">{l.actor_name || 'System'}</p>
                      <p className="text-xs text-slate-400">{l.actor_email}</p>
                    </td>
                    <td className="py-3 px-4 font-mono text-xs font-bold text-slate-800">
                      {l.action}
                    </td>
                    <td className="py-3 px-4 text-xs text-slate-600">
                      {l.entity_type} <span className="font-mono text-slate-400">{l.entity_id.slice(0, 8)}</span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      ) : (
        <div className="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse text-sm">
              <thead>
                <tr className="bg-slate-50 text-xs font-semibold uppercase text-slate-500 border-b border-slate-200">
                  <th className="py-3 px-4">Created</th>
                  <th className="py-3 px-4">Event Type</th>
                  <th className="py-3 px-4">Status</th>
                  <th className="py-3 px-4">Attempts</th>
                  <th className="py-3 px-4">Last Error</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {outboxEvents.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="py-8 text-center text-slate-400">
                      No outbox events recorded yet.
                    </td>
                  </tr>
                ) : (
                  outboxEvents.map((ev) => (
                    <tr key={ev.id} className="hover:bg-slate-50">
                      <td className="py-3 px-4 text-xs text-slate-500 whitespace-nowrap">
                        {new Date(ev.created_at).toLocaleString()}
                      </td>
                      <td className="py-3 px-4 font-mono text-xs font-bold text-slate-900">
                        {ev.event_type}
                      </td>
                      <td className="py-3 px-4">
                        <span
                          className={`text-xs font-semibold uppercase px-2 py-0.5 rounded-full ${
                            ev.status === 'completed'
                              ? 'bg-emerald-100 text-emerald-800'
                              : ev.status === 'dead_letter'
                              ? 'bg-red-100 text-red-800'
                              : 'bg-amber-100 text-amber-800'
                          }`}
                        >
                          {ev.status}
                        </span>
                      </td>
                      <td className="py-3 px-4 font-mono text-xs text-slate-700">
                        {ev.attempts} / {ev.max_attempts}
                      </td>
                      <td className="py-3 px-4 text-xs text-red-600 max-w-xs truncate">
                        {ev.last_error || '—'}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
};
