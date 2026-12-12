import React, { useCallback, useEffect, useState } from 'react';
import { Archive, Cpu, Layers, Loader2, Plus, Printer, QrCode, X } from 'lucide-react';
import { api, ApiError, getStoredToken } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { Asset, ProductionLine } from '../types/api';

export const AssetsPage: React.FC = () => {
  const { activeFacility } = useAuth();
  const [lines, setLines] = useState<ProductionLine[]>([]);
  const [assets, setAssets] = useState<Asset[]>([]);
  const [loading, setLoading] = useState(true);

  // Add Line modal
  const [showAddLine, setShowAddLine] = useState(false);
  const [lineName, setLineName] = useState('');
  const [lineCode, setLineCode] = useState('');

  // Add Asset modal
  const [showAddAsset, setShowAddAsset] = useState(false);
  const [assetCode, setAssetCode] = useState('');
  const [assetName, setAssetName] = useState('');
  const [assetType, setAssetType] = useState('machine');
  const [manufacturer, setManufacturer] = useState('');
  const [model, setModel] = useState('');
  const [serialNumber, setSerialNumber] = useState('');
  const [lineId, setLineId] = useState('');
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  // QR Modal
  const [qrAsset, setQrAsset] = useState<Asset | null>(null);
  const [qrImageUrl, setQrImageUrl] = useState<string | null>(null);

  const loadData = useCallback(async () => {
    if (!activeFacility) return;
    setLoading(true);
    try {
      const [lineRes, astRes] = await Promise.all([
        api.facilities.listLines(activeFacility.id),
        api.assets.list(activeFacility.id),
      ]);
      setLines(lineRes);
      setAssets(astRes.items || []);
    } finally {
      setLoading(false);
    }
  }, [activeFacility]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleCreateLine = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeFacility) return;
    setFormError(null);
    setSubmitting(true);
    try {
      await api.facilities.createLine(activeFacility.id, {
        name: lineName,
        code: lineCode.toUpperCase(),
      });
      setLineName('');
      setLineCode('');
      setShowAddLine(false);
      await loadData();
    } catch (err) {
      setFormError(err instanceof ApiError ? err.detail || err.message : 'Failed to create line');
    } finally {
      setSubmitting(false);
    }
  };

  const handleCreateAsset = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeFacility) return;
    setFormError(null);
    setSubmitting(true);
    try {
      await api.assets.create(activeFacility.id, {
        production_line_id: lineId || null,
        asset_code: assetCode.toUpperCase(),
        name: assetName,
        asset_type: assetType,
        manufacturer,
        model,
        serial_number: serialNumber,
      });
      setAssetCode('');
      setAssetName('');
      setManufacturer('');
      setModel('');
      setSerialNumber('');
      setShowAddAsset(false);
      await loadData();
    } catch (err) {
      setFormError(err instanceof ApiError ? err.detail || err.message : 'Failed to register asset');
    } finally {
      setSubmitting(false);
    }
  };

  const handleRetire = async (asset: Asset) => {
    if (!activeFacility) return;
    if (!confirm(`Retire asset ${asset.asset_code}?`)) return;
    try {
      await api.assets.retire(activeFacility.id, asset.id);
      await loadData();
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to retire asset');
    }
  };

  const handleOpenQR = async (asset: Asset) => {
    if (!activeFacility) return;
    setQrAsset(asset);
    setQrImageUrl(null);
    const token = getStoredToken();
    const res = await fetch(
      `/api/v1/facilities/${activeFacility.id}/assets/${asset.id}/qr?base_url=${encodeURIComponent(
        window.location.origin
      )}`,
      {
        headers: token ? { Authorization: `Bearer ${token}` } : {},
        credentials: 'include',
      }
    );
    if (res.ok) {
      const blob = await res.blob();
      setQrImageUrl(URL.createObjectURL(blob));
    }
  };

  const closeQRModal = () => {
    if (qrImageUrl) URL.revokeObjectURL(qrImageUrl);
    setQrAsset(null);
    setQrImageUrl(null);
  };

  if (!activeFacility) return null;
  const lineMap = new Map(lines.map((l) => [l.id, l]));

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h2 className="text-2xl font-bold text-slate-900">Assets & Production Lines</h2>
          <p className="text-sm text-slate-500">Manage facility equipment registry and assembly lines.</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            onClick={() => {
              setFormError(null);
              setShowAddLine(true);
            }}
            className="inline-flex items-center gap-2 bg-white border border-slate-300 hover:bg-slate-50 text-slate-700 px-4 py-2 rounded-lg text-sm font-semibold shadow-sm"
          >
            <Layers className="w-4 h-4" />
            Add Line
          </button>
          <button
            onClick={() => {
              setFormError(null);
              setShowAddAsset(true);
            }}
            className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white px-4 py-2 rounded-lg text-sm font-semibold shadow-sm"
          >
            <Plus className="w-4 h-4" />
            Register Asset
          </button>
        </div>
      </div>

      {/* Production Lines */}
      <div className="bg-white rounded-xl border border-slate-200 shadow-sm p-5">
        <h3 className="text-sm font-bold uppercase tracking-wider text-slate-500 mb-3">
          Production Lines ({lines.length})
        </h3>
        {lines.length === 0 ? (
          <p className="text-sm text-slate-400">No production lines created yet.</p>
        ) : (
          <div className="flex flex-wrap gap-2">
            {lines.map((l) => (
              <div
                key={l.id}
                className="bg-slate-50 border border-slate-200 rounded-lg px-3.5 py-2 flex items-center gap-2"
              >
                <span className="font-mono text-xs font-bold text-amber-600">{l.code}</span>
                <span className="text-sm font-medium text-slate-800">{l.name}</span>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Assets Table */}
      <div className="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
        <div className="px-5 py-4 border-b border-slate-200">
          <h3 className="font-semibold text-slate-900">Equipment Registry</h3>
        </div>
        {loading ? (
          <div className="p-8 flex justify-center">
            <Loader2 className="w-6 h-6 animate-spin text-amber-500" />
          </div>
        ) : assets.length === 0 ? (
          <div className="p-8 text-center text-sm text-slate-500">No assets registered yet.</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="bg-slate-50 text-xs font-semibold uppercase text-slate-500 border-b border-slate-200">
                  <th className="py-3 px-4">Code</th>
                  <th className="py-3 px-4">Name</th>
                  <th className="py-3 px-4">Line</th>
                  <th className="py-3 px-4">Type / Model</th>
                  <th className="py-3 px-4">Status</th>
                  <th className="py-3 px-4 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 text-sm">
                {assets.map((ast) => {
                  const line = ast.production_line_id ? lineMap.get(ast.production_line_id) : null;
                  return (
                    <tr key={ast.id} className="hover:bg-slate-50">
                      <td className="py-3 px-4 font-mono font-bold text-slate-900">{ast.asset_code}</td>
                      <td className="py-3 px-4 font-medium text-slate-900">{ast.name}</td>
                      <td className="py-3 px-4 text-slate-600">{line ? line.name : '—'}</td>
                      <td className="py-3 px-4 text-slate-600">
                        {ast.asset_type} {ast.manufacturer && `• ${ast.manufacturer}`} {ast.model}
                      </td>
                      <td className="py-3 px-4">
                        <span
                          className={`text-xs font-semibold uppercase px-2 py-0.5 rounded-full ${
                            ast.status === 'active'
                              ? 'bg-emerald-100 text-emerald-700'
                              : ast.status === 'retired'
                              ? 'bg-slate-200 text-slate-600'
                              : 'bg-amber-100 text-amber-700'
                          }`}
                        >
                          {ast.status}
                        </span>
                      </td>
                      <td className="py-3 px-4 text-right space-x-3">
                        <button
                          onClick={() => handleOpenQR(ast)}
                          className="inline-flex items-center gap-1 text-xs font-semibold text-slate-600 hover:text-slate-900"
                        >
                          <QrCode className="w-3.5 h-3.5" /> QR
                        </button>
                        {ast.status !== 'retired' && (
                          <button
                            onClick={() => handleRetire(ast)}
                            className="inline-flex items-center gap-1 text-xs font-semibold text-slate-500 hover:text-red-600"
                          >
                            <Archive className="w-3.5 h-3.5" /> Retire
                          </button>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Add Line Modal */}
      {showAddLine && (
        <div className="fixed inset-0 bg-slate-900/60 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-2xl shadow-xl w-full max-w-md overflow-hidden">
            <div className="px-6 py-4 border-b border-slate-200 flex items-center justify-between">
              <h3 className="font-bold text-slate-900">Add Production Line</h3>
              <button onClick={() => setShowAddLine(false)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>
            <form onSubmit={handleCreateLine} className="p-6 space-y-4">
              {formError && (
                <div className="bg-red-50 border border-red-200 text-red-700 px-3 py-2 rounded-lg text-sm">
                  {formError}
                </div>
              )}
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Line Code</label>
                <input
                  type="text"
                  required
                  value={lineCode}
                  onChange={(e) => setLineCode(e.target.value)}
                  placeholder="LINE-A"
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm uppercase"
                />
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Line Name</label>
                <input
                  type="text"
                  required
                  value={lineName}
                  onChange={(e) => setLineName(e.target.value)}
                  placeholder="Stamping Line A"
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                />
              </div>
              <div className="flex justify-end gap-2">
                <button type="button" onClick={() => setShowAddLine(false)} className="px-4 py-2 text-sm text-slate-600">
                  Cancel
                </button>
                <button type="submit" disabled={submitting} className="bg-slate-900 text-white px-5 py-2 rounded-lg text-sm font-semibold">
                  Save Line
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Register Asset Modal */}
      {showAddAsset && (
        <div className="fixed inset-0 bg-slate-900/60 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-2xl shadow-xl w-full max-w-lg overflow-hidden">
            <div className="px-6 py-4 border-b border-slate-200 flex items-center justify-between">
              <h3 className="font-bold text-slate-900 flex items-center gap-2">
                <Cpu className="w-4 h-4 text-amber-500" /> Register Asset
              </h3>
              <button onClick={() => setShowAddAsset(false)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>
            <form onSubmit={handleCreateAsset} className="p-6 space-y-4">
              {formError && (
                <div className="bg-red-50 border border-red-200 text-red-700 px-3 py-2 rounded-lg text-sm">
                  {formError}
                </div>
              )}
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">Asset Code</label>
                  <input
                    type="text"
                    required
                    value={assetCode}
                    onChange={(e) => setAssetCode(e.target.value)}
                    placeholder="PRESS-01"
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm uppercase"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">Type</label>
                  <input
                    type="text"
                    required
                    value={assetType}
                    onChange={(e) => setAssetType(e.target.value)}
                    placeholder="press / cnc / conveyor"
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                  />
                </div>
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">Asset Name</label>
                <input
                  type="text"
                  required
                  value={assetName}
                  onChange={(e) => setAssetName(e.target.value)}
                  placeholder="Hydraulic Press 500T"
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                />
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 mb-1">
                  Production Line (Optional)
                </label>
                <select
                  value={lineId}
                  onChange={(e) => setLineId(e.target.value)}
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                >
                  <option value="">Unassigned</option>
                  {lines.map((l) => (
                    <option key={l.id} value={l.id}>
                      {l.code} — {l.name}
                    </option>
                  ))}
                </select>
              </div>
              <div className="grid grid-cols-3 gap-2">
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">Manufacturer</label>
                  <input
                    type="text"
                    value={manufacturer}
                    onChange={(e) => setManufacturer(e.target.value)}
                    placeholder="Schuler"
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">Model</label>
                  <input
                    type="text"
                    value={model}
                    onChange={(e) => setModel(e.target.value)}
                    placeholder="HP-500"
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-slate-700 mb-1">Serial #</label>
                  <input
                    type="text"
                    value={serialNumber}
                    onChange={(e) => setSerialNumber(e.target.value)}
                    placeholder="SN-1002"
                    className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                  />
                </div>
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button type="button" onClick={() => setShowAddAsset(false)} className="px-4 py-2 text-sm text-slate-600">
                  Cancel
                </button>
                <button type="submit" disabled={submitting} className="bg-slate-900 text-white px-5 py-2 rounded-lg text-sm font-semibold">
                  {submitting ? 'Saving...' : 'Register Asset'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Asset QR Sticker Modal */}
      {qrAsset && (
        <div className="fixed inset-0 bg-slate-900/60 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-2xl shadow-xl w-full max-w-sm overflow-hidden text-center">
            <div className="px-6 py-4 border-b border-slate-200 flex items-center justify-between">
              <h3 className="font-bold text-slate-900 flex items-center gap-2">
                <QrCode className="w-4 h-4 text-amber-500" /> Machine QR Sticker
              </h3>
              <button onClick={closeQRModal} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>
            <div className="p-6 space-y-4">
              <div className="border-2 border-dashed border-slate-300 rounded-xl p-4 inline-block bg-white">
                {qrImageUrl ? (
                  <img src={qrImageUrl} alt={qrAsset.asset_code} className="w-48 h-48 mx-auto" />
                ) : (
                  <div className="w-48 h-48 flex items-center justify-center">
                    <Loader2 className="w-6 h-6 animate-spin text-amber-500" />
                  </div>
                )}
                <p className="font-mono font-bold text-base text-slate-900 mt-2">
                  {qrAsset.asset_code}
                </p>
                <p className="text-xs text-slate-500">{qrAsset.name}</p>
              </div>
              <p className="text-xs text-slate-500">
                Scan to report downtime directly for this machine.
              </p>
              <div className="flex justify-center gap-2">
                <button
                  onClick={() => window.print()}
                  className="inline-flex items-center gap-1.5 bg-slate-900 text-white px-4 py-2 rounded-lg text-xs font-semibold"
                >
                  <Printer className="w-4 h-4" /> Print Sticker
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
