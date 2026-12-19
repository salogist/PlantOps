export interface ProblemDetails {
  type?: string;
  title: string;
  status: number;
  detail?: string;
  instance?: string;
  code?: string;
}

export interface PaginatedResponse<T> {
  items: T[];
  total_count: number;
  limit: number;
  offset: number;
}

export interface User {
  id: string;
  email: string;
  full_name: string;
  status: string;
}

export interface Membership {
  organization_id: string;
  role: 'owner' | 'administrator' | 'maintenance_manager' | 'technician' | 'operator' | 'viewer';
  facility_scope: string[];
  status: string;
}

export interface MeResponse {
  user: User;
  memberships: Membership[];
}

export interface Organization {
  id: string;
  name: string;
  created_at?: string;
}

export interface Facility {
  id: string;
  organization_id: string;
  name: string;
  code: string;
  time_zone: string;
  status?: string;
}

export interface ProductionLine {
  id: string;
  facility_id: string;
  name: string;
  code: string;
  status: string;
}

export interface Asset {
  id: string;
  organization_id: string;
  facility_id: string;
  production_line_id: string | null;
  asset_code: string;
  name: string;
  asset_type: string;
  manufacturer: string;
  model: string;
  serial_number: string;
  status: 'active' | 'maintenance' | 'retired';
  created_at: string;
}

export type DowntimeCategory =
  | 'mechanical'
  | 'electrical'
  | 'power_outage'
  | 'material_shortage'
  | 'process_issue'
  | 'operator_reported'
  | 'other';

export interface DowntimeEvent {
  id: string;
  organization_id: string;
  facility_id: string;
  asset_id: string;
  production_line_id: string | null;
  category: DowntimeCategory;
  description: string;
  started_at: string;
  ended_at: string | null;
  status: 'open' | 'resolved' | 'cancelled';
  reported_by_user_id: string;
  resolved_by_user_id: string | null;
  created_at: string;
}

export type WorkOrderPriority = 'low' | 'normal' | 'high' | 'critical';
export type WorkOrderStatus = 'open' | 'in_progress' | 'on_hold' | 'completed' | 'cancelled';

export interface WorkOrder {
  id: string;
  organization_id: string;
  facility_id: string;
  asset_id: string;
  downtime_event_id: string | null;
  title: string;
  description: string;
  priority: WorkOrderPriority;
  status: WorkOrderStatus;
  assigned_to_user_id: string | null;
  due_at: string | null;
  started_at: string | null;
  completed_at: string | null;
  resolution_summary: string;
  created_at: string;
}

export interface WorkOrderNote {
  id: string;
  work_order_id: string;
  author_user_id: string;
  note: string;
  created_at: string;
}

export interface FacilityShift {
  id: string;
  facility_id: string;
  name: string;
  starts_at_local: string;
  ends_at_local: string;
  time_zone: string;
}

export interface EnergyAvailabilityWindow {
  id: string;
  facility_id: string;
  window_type: 'planned_outage' | 'unplanned_outage' | 'limited_supply' | 'normal_availability';
  starts_at: string;
  ends_at: string;
  description: string;
  source: string;
}

export interface DowntimeSummary {
  total_events: number;
  open_events: number;
  resolved_events: number;
  total_downtime_minutes: number;
  mttr_minutes: number;
  estimated_cost?: string;
}

export interface CategoryBreakdown {
  category: string;
  event_count: number;
  total_minutes: number;
}

export interface WorkOrderMetrics {
  total_work_orders: number;
  open_count: number;
  in_progress_count: number;
  completed_count: number;
  avg_completion_minutes: number;
}

export interface OrganizationMember {
  id: string;
  user_id: string;
  email: string;
  full_name: string;
  role: Membership['role'];
  status: string;
  created_at: string;
}

export interface AuditLogEntry {
  id: string;
  actor_email: string;
  actor_name: string;
  action: string;
  entity_type: string;
  entity_id: string;
  occurred_at: string;
  metadata: Record<string, unknown>;
}

export interface OutboxEventEntry {
  id: string;
  facility_id: string;
  aggregate_type: string;
  aggregate_id: string;
  event_type: string;
  status: 'pending' | 'processing' | 'completed' | 'dead_letter';
  attempts: number;
  max_attempts: number;
  last_error: string;
  next_attempt_at: string;
  created_at: string;
  processed_at: string | null;
}
