import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8088';
const USERNAME = __ENV.USERNAME || 'admin';
const PASSWORD = __ENV.PASSWORD || 'admin123';

export const options = {
  thresholds: {
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
    http_req_failed: ['rate<0.01'],
  },
  scenarios: {
    smoke: {
      executor: 'constant-vus',
      vus: 1,
      duration: '30s',
      tags: { scenario: 'smoke' },
    },
    baseline: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 10 },
        { duration: '1m', target: 10 },
        { duration: '30s', target: 50 },
        { duration: '2m', target: 50 },
        { duration: '30s', target: 0 },
      ],
      tags: { scenario: 'baseline' },
      startTime: '30s',
    },
  },
};

let authToken = '';

function login() {
  const loginRes = http.post(`${BASE_URL}/api/v1/auth/login`, JSON.stringify({
    username: USERNAME,
    password: PASSWORD,
  }), {
    headers: { 'Content-Type': 'application/json' },
  });

  check(loginRes, {
    'login successful': (r) => r.status === 200,
  });

  if (loginRes.status === 200) {
    const body = loginRes.json();
    authToken = body.data?.access_token || body.access_token || '';
  }
  return authToken;
}

function authHeaders() {
  return {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${authToken}`,
  };
}

export default function () {
  if (!authToken) {
    login();
    sleep(1);
  }

  const headers = authHeaders();

  const responses = {
    health: http.get(`${BASE_URL}/health`, { tags: { endpoint: 'health' } }),

    dashboard: http.get(`${BASE_URL}/api/v1/dashboard/stats`, {
      headers,
      tags: { endpoint: 'dashboard' },
    }),

    projects_list: http.get(`${BASE_URL}/api/v1/projects?page=1&page_size=20`, {
      headers,
      tags: { endpoint: 'projects_list' },
    }),

    materials_list: http.get(`${BASE_URL}/api/v1/materials?page=1&page_size=20`, {
      headers,
      tags: { endpoint: 'materials_list' },
    }),

    contracts_list: http.get(`${BASE_URL}/api/v1/contracts?page=1&page_size=20`, {
      headers,
      tags: { endpoint: 'contracts_list' },
    }),
  };

  for (const [name, res] of Object.entries(responses)) {
    check(res, {
      [`${name} status 200`]: (r) => r.status === 200,
    });
  }

  sleep(1);
}

export function handleSummary(data) {
  const summary = {
    metrics: {
      http_req_duration: {
        avg: data.metrics.http_req_duration.values.avg,
        med: data.metrics.http_req_duration.values.med,
        p95: data.metrics.http_req_duration.values['p(95)'],
        p99: data.metrics.http_req_duration.values['p(99)'],
        max: data.metrics.http_req_duration.values.max,
      },
      http_req_failed: {
        rate: data.metrics.http_req_failed.values.rate,
      },
      iterations: data.metrics.iterations.values.count,
      vus_max: data.metrics.vus_max.values.max,
    },
    thresholds: Object.fromEntries(
      Object.entries(data.thresholds).map(([k, v]) => [k, { ok: v.ok, fails: v.fails }])
    ),
  };
  return {
    stdout: JSON.stringify(summary, null, 2),
    'performance-baseline.json': JSON.stringify(data, null, 2),
    'performance-summary.json': JSON.stringify(summary, null, 2),
  };
}
