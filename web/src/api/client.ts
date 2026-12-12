import type {
  Asset,
  AuditLogEntry,
  CategoryBreakdown,
  DowntimeEvent,
  DowntimeSummary,
  EnergyAvailabilityWindow,
  Facility,
  FacilityShift,
  MeResponse,
  Organization,
  OrganizationMember,
  OutboxEventEntry,
  PaginatedResponse,
  ProblemDetails,
  ProductionLine,
  WorkOrder,
  WorkOrderMetrics,
  WorkOrderNote,
} from '../types/api';

const TOKEN_KEY = 'plantops_token';

export class ApiError extends Error {
  status: number;
  code?: string;
  detail?: string;

  constructor(problem: ProblemDetails) {
    super(problem.detail || problem.title || `HTTP ${problem.status}`);
    this.status = problem.status;
    this.code = problem.code;
    this.detail = problem.detail;
  }
}

export function getStoredToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setStoredToken(token: string | null) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token);
  } else {
    localStorage.removeItem(TOKEN_KEY);
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers || {});
  if (!headers.has('Content-Type') && options.body && typeof options.body === 'string') {
    headers.set('Content-Type', 'application/json');
  }

  const token = getStoredToken();
  if (token && !headers.has('Authorization')) {
    headers.set('Authorization', `Bearer ${token}`);
  }

  const res = await fetch(`/api/v1${path}`, {
    ...options,
    headers,
    credentials: 'include',
  });

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  let data: unknown = undefined;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
  }

  if (!res.ok) {
    if (data && typeof data === 'object' && 'title' in data) {
      throw new ApiError(data as ProblemDetails);
    }
    throw new ApiError({
      title: res.statusText || 'Request failed',
      status: res.status,
      detail: typeof data === 'string' ? data : undefined,
    });
  }

  return data as T;
}

export const api = {
  auth: {
    register: (body: {
      email: string;
      password: string;
      full_name: string;
      organization_name: string;
      facility_name: string;
      facility_code: string;
      facility_time_zone: string;
    }) =>
      request<{
        user: MeResponse['user'];
        organization: Organization;
        facility: Facility;
        token: string;
      }>('/auth/register', { method: 'POST', body: JSON.stringify(body) }),

    login: (body: { email: string; password: string }) =>
      request<{ user: MeResponse['user']; token: string }>('/auth/login', {
        method: 'POST',
        body: JSON.stringify(body),
      }),

    logout: () => request<void>('/auth/logout', { method: 'POST' }),

    me: () => request<MeResponse>('/auth/me'),
  },

  organizations: {
    list: async () => (await request<Organization[] | null>('/organizations?limit=100')) || [],
    listMembers: async (orgId: string) =>
      (await request<OrganizationMember[] | null>(`/organizations/${orgId}/members`)) || [],
    addMember: (orgId: string, body: { email: string; full_name: string; role: string }) =>
      request<OrganizationMember>(`/organizations/${orgId}/members`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    listAuditLogs: async (orgId: string) =>
      (await request<AuditLogEntry[] | null>(`/organizations/${orgId}/audit-logs?limit=50`)) || [],
    listOutboxEvents: async (orgId: string) =>
      (await request<OutboxEventEntry[] | null>(
        `/organizations/${orgId}/outbox-events?limit=50`
      )) || [],
  },

  facilities: {
    list: async (orgId: string) =>
      (await request<Facility[] | null>(`/organizations/${orgId}/facilities?limit=100`)) || [],
    create: (orgId: string, body: { name: string; code: string; time_zone: string }) =>
      request<Facility>(`/organizations/${orgId}/facilities`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    listLines: async (facilityId: string) =>
      (await request<ProductionLine[] | null>(
        `/facilities/${facilityId}/production-lines?limit=100`
      )) || [],
    createLine: (facilityId: string, body: { name: string; code: string }) =>
      request<ProductionLine>(`/facilities/${facilityId}/production-lines`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
  },

  assets: {
    list: (facilityId: string) =>
      request<PaginatedResponse<Asset>>(`/facilities/${facilityId}/assets?limit=100`),
    create: (
      facilityId: string,
      body: {
        production_line_id?: string | null;
        asset_code: string;
        name: string;
        asset_type: string;
        manufacturer?: string;
        model?: string;
        serial_number?: string;
      }
    ) =>
      request<Asset>(`/facilities/${facilityId}/assets`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    retire: (facilityId: string, assetId: string) =>
      request<Asset>(`/facilities/${facilityId}/assets/${assetId}/retire`, {
        method: 'POST',
      }),
  },

  downtime: {
    list: (facilityId: string, status?: string) => {
      const q = status ? `&status=${encodeURIComponent(status)}` : '';
      return request<PaginatedResponse<DowntimeEvent>>(
        `/facilities/${facilityId}/downtime-events?limit=100${q}`
      );
    },
    report: (
      facilityId: string,
      body: {
        asset_id: string;
        category: string;
        description: string;
        started_at?: string;
      }
    ) =>
      request<DowntimeEvent>(`/facilities/${facilityId}/downtime-events`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    resolve: (facilityId: string, eventId: string, body: { ended_at?: string }) =>
      request<DowntimeEvent>(`/facilities/${facilityId}/downtime-events/${eventId}/resolve`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    cancel: (facilityId: string, eventId: string) =>
      request<DowntimeEvent>(`/facilities/${facilityId}/downtime-events/${eventId}/cancel`, {
        method: 'POST',
      }),
  },

  workOrders: {
    list: (facilityId: string, status?: string) => {
      const q = status ? `&status=${encodeURIComponent(status)}` : '';
      return request<PaginatedResponse<WorkOrder>>(
        `/facilities/${facilityId}/work-orders?limit=100${q}`
      );
    },
    create: (
      facilityId: string,
      body: {
        asset_id: string;
        downtime_event_id?: string | null;
        title: string;
        description: string;
        priority: string;
        due_at?: string;
      }
    ) =>
      request<WorkOrder>(`/facilities/${facilityId}/work-orders`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    updateStatus: (facilityId: string, workOrderId: string, status: string) =>
      request<WorkOrder>(`/facilities/${facilityId}/work-orders/${workOrderId}/status`, {
        method: 'PATCH',
        body: JSON.stringify({ status }),
      }),
    complete: (
      facilityId: string,
      workOrderId: string,
      body: { resolution_summary: string; completed_at?: string }
    ) =>
      request<WorkOrder>(`/facilities/${facilityId}/work-orders/${workOrderId}/complete`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    listNotes: async (facilityId: string, workOrderId: string) =>
      (await request<WorkOrderNote[] | null>(
        `/facilities/${facilityId}/work-orders/${workOrderId}/notes?limit=100`
      )) || [],
    addNote: (facilityId: string, workOrderId: string, note: string) =>
      request<WorkOrderNote>(`/facilities/${facilityId}/work-orders/${workOrderId}/notes`, {
        method: 'POST',
        body: JSON.stringify({ note }),
      }),
  },

  scheduling: {
    listShifts: async (facilityId: string) =>
      (await request<FacilityShift[] | null>(`/facilities/${facilityId}/shifts?limit=100`)) || [],
    createShift: (
      facilityId: string,
      body: { name: string; starts_at_local: string; ends_at_local: string; time_zone: string }
    ) =>
      request<FacilityShift>(`/facilities/${facilityId}/shifts`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    listEnergyWindows: async (facilityId: string) =>
      (await request<EnergyAvailabilityWindow[] | null>(
        `/facilities/${facilityId}/energy-windows?limit=100`
      )) || [],
    createEnergyWindow: (
      facilityId: string,
      body: {
        window_type: string;
        starts_at: string;
        ends_at: string;
        description: string;
        source: string;
      }
    ) =>
      request<EnergyAvailabilityWindow>(`/facilities/${facilityId}/energy-windows`, {
        method: 'POST',
        body: JSON.stringify(body),
      }),
    deleteEnergyWindow: (facilityId: string, windowId: string) =>
      request<void>(`/facilities/${facilityId}/energy-windows/${windowId}`, { method: 'DELETE' }),
  },

  analytics: {
    downtimeSummary: (facilityId: string) =>
      request<DowntimeSummary>(`/facilities/${facilityId}/analytics/downtime-summary`),
    byCategory: async (facilityId: string) =>
      (await request<CategoryBreakdown[] | null>(
        `/facilities/${facilityId}/analytics/by-category`
      )) || [],
    workOrders: (facilityId: string) =>
      request<WorkOrderMetrics>(`/facilities/${facilityId}/analytics/work-orders`),
    exportCsvUrl: (facilityId: string) => `/api/v1/facilities/${facilityId}/analytics/export`,
  },
};
