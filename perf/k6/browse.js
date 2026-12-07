// A visitor reading Monitor, and the homepage's live strip polling the API.
// Nobody signs in. make perf runs this against a local build; see
// docs/PERFORMANCE.md. Keep the thresholds.
import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE = __ENV.BASE || 'http://127.0.0.1:8090';

export const options = {
  scenarios: {
    browse: { executor: 'constant-vus', vus: 20, duration: '30s' },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<200'],
  },
};

export default function () {
  const overview = http.get(`${BASE}/monitor/`);
  check(overview, { 'overview 200': (r) => r.status === 200 });
  const summary = http.get(`${BASE}/api/monitor/v1/summary`);
  check(summary, { 'summary 200': (r) => r.status === 200 });
  const assurance = http.get(`${BASE}/api/monitor/v1/assurance`);
  check(assurance, { 'assurance 200': (r) => r.status === 200 });
  sleep(1);
}
