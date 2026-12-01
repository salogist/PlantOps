import http from 'k6/http';
import { check, sleep } from 'k6';
import { uuidv4 } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

export const options = {
  scenarios: {
    operator_downtime_traffic: {
      executor: 'ramping-vus',
      startVUs: 5,
      stages: [
        { duration: '20s', target: 50 },
        { duration: '1m', target: 100 },
        { duration: '20s', target: 0 },
      ],
    },
  },
  thresholds: {
    // Availability SLO: < 0.1% 5xx / failed requests
    http_req_failed: ['rate<0.001'],
    // Operator Downtime Reporting Latency SLO: p95 < 150ms, p99 < 400ms
    'http_req_duration{endpoint:downtime_report}': ['p(95)<150', 'p(99)<400'],
    'http_req_duration{endpoint:analytics_summary}': ['p(95)<300'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export function setup() {
  const suffix = uuidv4().slice(0, 8);
  const regPayload = JSON.stringify({
    email: `k6_${suffix}@plantops.local`,
    password: 'LoadTestPassword123!',
    full_name: 'K6 Load Operator',
    organization_name: `Load Org ${suffix}`,
    facility_name: 'Load Plant',
    facility_code: `K6-${suffix}`,
    facility_time_zone: 'UTC',
  });

  const regRes = http.post(`${BASE_URL}/api/v1/auth/register`, regPayload, {
    headers: { 'Content-Type': 'application/json' },
  });
  check(regRes, { 'setup register 201': (r) => r.status === 201 });
  const regBody = regRes.json();

  return {
    token: regBody.token,
    facilityId: regBody.facility.id,
  };
}

export default function (data) {
  const headers = {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${data.token}`,
  };

  // Each VU creates its own asset once per iteration to test concurrent downtime reporting cleanly
  const assetCode = `AST-${__VU}-${__ITER}-${uuidv4().slice(0, 4)}`;
  const assetRes = http.post(
    `${BASE_URL}/api/v1/facilities/${data.facilityId}/assets`,
    JSON.stringify({
      asset_code: assetCode,
      name: `Load Press ${assetCode}`,
      asset_type: 'press',
    }),
    { headers, tags: { endpoint: 'asset_create' } }
  );
  check(assetRes, { 'asset created': (r) => r.status === 201 });
  const assetId = assetRes.json('id');

  // Report downtime with Idempotency-Key
  const idemKey = uuidv4();
  const dtPayload = JSON.stringify({
    asset_id: assetId,
    category: 'mechanical',
    description: 'k6 load test stoppage',
  });

  const dtRes = http.post(
    `${BASE_URL}/api/v1/facilities/${data.facilityId}/downtime-events`,
    dtPayload,
    {
      headers: { ...headers, 'Idempotency-Key': idemKey },
      tags: { endpoint: 'downtime_report' },
    }
  );
  check(dtRes, { 'downtime reported 201': (r) => r.status === 201 });
  const dtId = dtRes.json('id');

  // Resolve downtime
  const resRes = http.post(
    `${BASE_URL}/api/v1/facilities/${data.facilityId}/downtime-events/${dtId}/resolve`,
    JSON.stringify({}),
    { headers, tags: { endpoint: 'downtime_resolve' } }
  );
  check(resRes, { 'downtime resolved 200': (r) => r.status === 200 });

  // Manager analytics check
  const anaRes = http.get(
    `${BASE_URL}/api/v1/facilities/${data.facilityId}/analytics/downtime-summary`,
    { headers, tags: { endpoint: 'analytics_summary' } }
  );
  check(anaRes, { 'analytics 200': (r) => r.status === 200 });

  sleep(0.2);
}
