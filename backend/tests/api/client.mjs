// Shared helpers for the API tests.
// Set API_BASE_URL to test another server, e.g.
//   API_BASE_URL=https://api.example.com/api/v1 node run.mjs
export const BASE = (process.env.API_BASE_URL ?? 'http://127.0.0.1:8081/api/v1').replace(/\/+$/, '');
export const ORIGIN = new URL(BASE).origin;

let failures = 0;

export function check(name, ok, detail) {
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}${detail ? ' :: ' + detail : ''}`);
  if (!ok) failures++;
}

export async function request(method, path, { token, body, form } = {}) {
  const headers = { Accept: 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  let payload = form ?? body;
  if (body !== undefined && !form) {
    headers['Content-Type'] = 'application/json';
    payload = JSON.stringify(body);
  }
  const res = await fetch(BASE + path, { method, headers, body: payload });
  const text = await res.text();
  let json = {};
  try {
    json = text ? JSON.parse(text) : {};
  } catch {
    json = { raw: text };
  }
  return { status: res.status, json };
}

export async function login(email, password) {
  const res = await request('POST', '/auth/login', { body: { email, password } });
  check(`login ${email}`, Boolean(res.json.accessToken ?? res.json.token), `status ${res.status}`);
  return res.json.accessToken ?? res.json.token;
}

/** Prints the result and ends the process with the right exit code. */
export function finish() {
  console.log(failures === 0 ? 'ALL PASS' : `${failures} FAILURES`);
  process.exit(failures === 0 ? 0 : 1);
}
