import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Trend } from 'k6/metrics';

const errors = new Counter('prediction_errors');
const latency = new Trend('prediction_latency', true);
const base = __ENV.BASE_URL || 'http://localhost:8080';
const scenario = __ENV.SCENARIO || 'normal';
export const options = scenario === 'scale'
  ? { stages: [{ duration: '1m', target: 20 }, { duration: '2m', target: 150 }, { duration: '4m', target: 250 }, { duration: '1m', target: 0 }], thresholds: { http_req_failed: ['rate<0.02'], http_req_duration: ['p(95)<1500'] } }
  : { stages: [{ duration: '30s', target: 10 }, { duration: '2m', target: 40 }, { duration: '30s', target: 0 }], thresholds: { http_req_failed: ['rate<0.01'], http_req_duration: ['p(95)<500'] } };
export default function () {
  const res = http.post(`${base}/predict`, JSON.stringify({ amount: 5000, country_risk: 0.9, transactions_last_hour: 8, account_age_days: 12 }), { headers: { 'Content-Type': 'application/json' } });
  latency.add(res.timings.duration);
  const ok = check(res, { 'status is 200': r => r.status === 200, 'response contains probability': r => { try { const j = r.json(); return typeof j.fraud_probability === 'number' && typeof j.fraud === 'boolean'; } catch (_) { return false; } } });
  if (!ok) errors.add(1);
  sleep(0.05);
}
