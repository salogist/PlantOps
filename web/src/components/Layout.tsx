import React from 'react';
import {
  Activity,
  AlertTriangle,
  BarChart3,
  Calendar,
  Factory,
  LogOut,
  Shield,
  Wrench,
  Cpu,
} from 'lucide-react';
import { useAuth } from '../context/AuthContext';

export type NavTab = 'dashboard' | 'downtime' | 'workorders' | 'assets' | 'calendar' | 'analytics' | 'admin';

interface LayoutProps {
  activeTab: NavTab;
  onSelectTab: (tab: NavTab) => void;
  children: React.ReactNode;
}

const navItems: { id: NavTab; label: string; icon: React.ComponentType<{ className?: string }> }[] = [
  { id: 'dashboard', label: 'Plant Overview', icon: Activity },
  { id: 'downtime', label: 'Downtime Log', icon: AlertTriangle },
  { id: 'workorders', label: 'Work Orders', icon: Wrench },
  { id: 'assets', label: 'Assets & Lines', icon: Cpu },
  { id: 'calendar', label: 'Shifts & Energy', icon: Calendar },
  { id: 'analytics', label: 'Analytics', icon: BarChart3 },
  { id: 'admin', label: 'Admin & Audit', icon: Shield },
];

export const Layout: React.FC<LayoutProps> = ({ activeTab, onSelectTab, children }) => {
  const { user, memberships, activeOrg, facilities, activeFacility, setActiveFacility, logout } =
    useAuth();

  const role = memberships[0]?.role || 'viewer';

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col md:flex-row">
      {/* Desktop Sidebar */}
      <aside className="hidden md:flex md:w-64 md:flex-col bg-slate-900 text-slate-100 shrink-0">
        <div className="p-5 border-b border-slate-800 flex items-center gap-3">
          <div className="bg-amber-500 text-slate-950 p-2 rounded-lg">
            <Factory className="w-5 h-5" />
          </div>
          <div>
            <h1 className="font-bold text-lg tracking-tight text-white leading-none">PlantOps</h1>
            <p className="text-xs text-slate-400 mt-1 truncate max-w-[150px]">
              {activeOrg?.name || 'Operations'}
            </p>
          </div>
        </div>

        {/* Facility Selector */}
        <div className="p-4 border-b border-slate-800">
          <label className="block text-[11px] font-semibold uppercase tracking-wider text-slate-400 mb-1.5">
            Active Facility
          </label>
          <select
            value={activeFacility?.id || ''}
            onChange={(e) => {
              const found = facilities.find((f) => f.id === e.target.value);
              if (found) setActiveFacility(found);
            }}
            className="w-full bg-slate-800 border border-slate-700 text-slate-100 text-sm rounded-lg px-2.5 py-2 focus:outline-none focus:ring-2 focus:ring-amber-500"
          >
            {facilities.map((f) => (
              <option key={f.id} value={f.id}>
                {f.code} — {f.name}
              </option>
            ))}
          </select>
        </div>

        {/* Navigation */}
        <nav className="flex-1 p-3 space-y-1">
          {navItems.map((item) => {
            const Icon = item.icon;
            const active = activeTab === item.id;
            return (
              <button
                key={item.id}
                onClick={() => onSelectTab(item.id)}
                className={`w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-colors ${
                  active
                    ? 'bg-amber-500 text-slate-950 shadow-sm'
                    : 'text-slate-300 hover:bg-slate-800 hover:text-white'
                }`}
              >
                <Icon className="w-4 h-4 shrink-0" />
                {item.label}
              </button>
            );
          })}
        </nav>

        {/* User Footer */}
        <div className="p-4 border-t border-slate-800">
          <div className="flex items-center justify-between gap-2">
            <div className="min-w-0">
              <p className="text-sm font-medium text-white truncate">{user?.full_name}</p>
              <span className="inline-block text-[11px] uppercase tracking-wide font-semibold text-amber-400">
                {role.replace('_', ' ')}
              </span>
            </div>
            <button
              onClick={logout}
              title="Sign Out"
              className="p-2 text-slate-400 hover:text-white hover:bg-slate-800 rounded-lg transition-colors"
            >
              <LogOut className="w-4 h-4" />
            </button>
          </div>
        </div>
      </aside>

      {/* Mobile Top Header */}
      <header className="md:hidden bg-slate-900 text-white px-4 py-3 flex items-center justify-between sticky top-0 z-20">
        <div className="flex items-center gap-2">
          <Factory className="w-5 h-5 text-amber-500" />
          <span className="font-bold tracking-tight">PlantOps</span>
        </div>
        <div className="flex items-center gap-2">
          <select
            value={activeFacility?.id || ''}
            onChange={(e) => {
              const found = facilities.find((f) => f.id === e.target.value);
              if (found) setActiveFacility(found);
            }}
            className="bg-slate-800 border border-slate-700 text-xs rounded px-2 py-1"
          >
            {facilities.map((f) => (
              <option key={f.id} value={f.id}>
                {f.code}
              </option>
            ))}
          </select>
          <button onClick={logout} className="p-1.5 text-slate-300 hover:text-white">
            <LogOut className="w-4 h-4" />
          </button>
        </div>
      </header>

      {/* Main Content */}
      <main className="flex-1 overflow-y-auto pb-20 md:pb-8">
        <div className="max-w-7xl mx-auto p-4 md:p-8">{children}</div>
      </main>

      {/* Mobile Bottom Nav */}
      <nav className="md:hidden fixed bottom-0 inset-x-0 bg-slate-900 border-t border-slate-800 flex justify-around py-2 z-20">
        {navItems.slice(0, 5).map((item) => {
          const Icon = item.icon;
          const active = activeTab === item.id;
          return (
            <button
              key={item.id}
              onClick={() => onSelectTab(item.id)}
              className={`flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium ${
                active ? 'text-amber-400' : 'text-slate-400'
              }`}
            >
              <Icon className="w-5 h-5" />
              <span>{item.label.split(' ')[0]}</span>
            </button>
          );
        })}
      </nav>
    </div>
  );
};
