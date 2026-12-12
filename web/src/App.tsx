import React, { useEffect, useState } from 'react';
import { Loader2 } from 'lucide-react';
import { AuthProvider, useAuth } from './context/AuthContext';
import { Layout, type NavTab } from './components/Layout';
import { AuthPage } from './pages/AuthPage';
import { DashboardPage } from './pages/DashboardPage';
import { DowntimePage } from './pages/DowntimePage';
import { WorkOrdersPage } from './pages/WorkOrdersPage';
import { AssetsPage } from './pages/AssetsPage';
import { CalendarPage } from './pages/CalendarPage';
import { AnalyticsPage } from './pages/AnalyticsPage';
import { AdminPage } from './pages/AdminPage';

const AppContent: React.FC = () => {
  const { user, loading, facilities, setActiveFacility } = useAuth();
  const [activeTab, setActiveTab] = useState<NavTab>('dashboard');
  const [preselectedAssetId, setPreselectedAssetId] = useState<string | null>(null);

  useEffect(() => {
    if (!user || facilities.length === 0) return;
    const params = new URLSearchParams(window.location.search);
    const facParam = params.get('facility');
    const assetParam = params.get('asset');
    const actionParam = params.get('action');

    if (facParam) {
      const matched = facilities.find((f) => f.id === facParam);
      if (matched) setActiveFacility(matched);
    }
    if (assetParam) {
      setPreselectedAssetId(assetParam);
    }
    if (actionParam === 'report-downtime') {
      setActiveTab('downtime');
    }
  }, [user, facilities, setActiveFacility]);

  if (loading) {
    return (
      <div className="min-h-screen bg-slate-900 flex items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-amber-500" />
      </div>
    );
  }

  if (!user) {
    return <AuthPage />;
  }

  return (
    <Layout activeTab={activeTab} onSelectTab={setActiveTab}>
      {activeTab === 'dashboard' && <DashboardPage onNavigate={setActiveTab} />}
      {activeTab === 'downtime' && <DowntimePage initialAssetId={preselectedAssetId} />}
      {activeTab === 'workorders' && <WorkOrdersPage />}
      {activeTab === 'assets' && <AssetsPage />}
      {activeTab === 'calendar' && <CalendarPage />}
      {activeTab === 'analytics' && <AnalyticsPage />}
      {activeTab === 'admin' && <AdminPage />}
    </Layout>
  );
};

export function App() {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  );
}

export default App;
