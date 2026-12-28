const TOKEN_KEY = 'qfa_autotrade_token';
const API_BASE = (import.meta.env.VITE_API_BASE_URL || '/api/v1').replace(/\/$/, '');

export function getToken() {
  try {
    return localStorage.getItem(TOKEN_KEY);
  } catch {
    return null;
  }
}

export function setToken(token) {
  try {
    localStorage.setItem(TOKEN_KEY, token);
  } catch {
    // ignore storage error
  }
}

export function clearToken() {
  try {
    localStorage.removeItem(TOKEN_KEY);
  } catch {
    // ignore storage error
  }
}

export class ApiError extends Error {
  constructor(message, status, payload) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.payload = payload;
  }
}

export async function apiRequest(path, options = {}) {
  const { method = 'GET', body, auth = true, headers = {} } = options;
  const finalHeaders = { Accept: 'application/json', ...headers };
  let bodyValue;

  if (body !== undefined) {
    if (body instanceof FormData) {
      bodyValue = body;
    } else {
      finalHeaders['Content-Type'] = 'application/json';
      bodyValue = JSON.stringify(body);
    }
  }

  if (auth) {
    const token = getToken();
    if (token) {
      finalHeaders.Authorization = `Bearer ${token}`;
    }
  }

  let resp;
  try {
    resp = await fetch(`${API_BASE}${path}`, {
      method,
      headers: finalHeaders,
      body: bodyValue,
      cache: 'no-store'
    });
  } catch {
    throw new ApiError('Tidak dapat terhubung ke server', 0, null);
  }

  let payload = null;
  const text = await resp.text();
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = null;
    }
  }

  if (!resp.ok) {
    if (resp.status === 401 && auth) {
      clearToken();
      window.dispatchEvent(new Event('auth:unauthorized'));
    }
    throw new ApiError(payload?.message || `Request gagal (${resp.status})`, resp.status, payload);
  }

  return payload?.data !== undefined ? payload.data : payload;
}

export const authApi = {
  register: (payload) => apiRequest('/auth/register', { method: 'POST', body: payload, auth: false }),
  login: (email, password) => apiRequest('/auth/login', { method: 'POST', body: { email, password }, auth: false }),
  me: () => apiRequest('/auth/me'),
  telegramLinkStart: () => apiRequest('/auth/telegram/link/start', { method: 'POST' }),
  telegramLoginStart: (email) => apiRequest('/auth/telegram/login/start', { method: 'POST', body: { email }, auth: false }),
  telegramLoginExchange: (token) => apiRequest('/auth/telegram/login/exchange', { method: 'POST', body: { token }, auth: false })
};

export const mt5Api = {
  list: () => apiRequest('/metatrader/accounts'),
  get: (id) => apiRequest(`/metatrader/accounts/${id}`),
  create: (payload) => apiRequest('/metatrader/accounts', { method: 'POST', body: payload }),
  update: (id, payload) => apiRequest(`/metatrader/accounts/${id}`, { method: 'PUT', body: payload }),
  remove: (id) => apiRequest(`/metatrader/accounts/${id}`, { method: 'DELETE' }),
  licenseSummary: () => apiRequest('/me/license-summary'),
  strategyList: (accountId) => apiRequest(`/metatrader/accounts/${accountId}/strategies`),
  strategyGet: (strategyId) => apiRequest(`/metatrader/strategies/${strategyId}`),
  strategyCreate: (accountId, payload) => apiRequest(`/metatrader/accounts/${accountId}/strategies`, { method: 'POST', body: payload }),
  strategyUpdate: (strategyId, payload) =>
    apiRequest(`/metatrader/strategies/${strategyId}`, { method: 'PUT', body: payload }),
  strategyDelete: (strategyId) => apiRequest(`/metatrader/strategies/${strategyId}`, { method: 'DELETE' }),
  adminList: () => apiRequest('/admin/mt5-accounts'),
  adminGet: (id) => apiRequest(`/admin/mt5-accounts/${id}`),
  adminUpdate: (id, payload) => apiRequest(`/admin/mt5-accounts/${id}`, { method: 'PATCH', body: payload }),
  adminBridgeEnv: (id) => apiRequest(`/admin/mt5-accounts/${id}/bridge-env`),
  adminGrantLicense: (id, payload) => apiRequest(`/admin/mt5-accounts/${id}/license`, { method: 'POST', body: payload }),
  adminRevokeLicense: (id) => apiRequest(`/admin/mt5-accounts/${id}/license`, { method: 'DELETE' })
};

// ---------------------------------------------------------------------------
// Raw helpers (public API, media, SSE, blob) — ditambahkan untuk Fase 3F-6F
// ---------------------------------------------------------------------------

function resolveURL(path) {
  if (!path) return API_BASE;
  if (/^https?:\/\//i.test(path)) return path;
  if (path.startsWith('/api/') || path.startsWith('/media/')) return path;
  return `${API_BASE}${path}`;
}

async function rawFetch(path, options = {}, { root = false } = {}) {
  const { method = 'GET', body, auth = true, headers = {} } = options;
  const finalHeaders = { Accept: 'application/json', ...headers };
  let bodyValue;
  if (body !== undefined) {
    if (body instanceof FormData) {
      bodyValue = body;
    } else {
      finalHeaders['Content-Type'] = 'application/json';
      bodyValue = JSON.stringify(body);
    }
  }
  if (auth) {
    const token = getToken();
    if (token) finalHeaders.Authorization = `Bearer ${token}`;
  }
  const url = root || path.startsWith('/api/public') || path.startsWith('/media/') ? path : resolveURL(path);
  let resp;
  try {
    resp = await fetch(url, { method, headers: finalHeaders, body: bodyValue });
  } catch {
    throw new ApiError('Tidak dapat terhubung ke server', 0, null);
  }
  let payload = null;
  const text = await resp.text();
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = null;
    }
  }
  if (!resp.ok) {
    if (resp.status === 401 && auth) {
      clearToken();
      window.dispatchEvent(new Event('auth:unauthorized'));
    }
    throw new ApiError(payload?.message || `Request gagal (${resp.status})`, resp.status, payload);
  }
  return payload;
}

export async function fetchBlob(path) {
  const headers = {};
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const url = resolveURL(path);
  let resp;
  try {
    resp = await fetch(url, { headers });
  } catch {
    throw new ApiError('Tidak dapat terhubung ke server', 0, null);
  }
  if (!resp.ok) throw new ApiError(`Gagal memuat file (${resp.status})`, resp.status, null);
  return resp.blob();
}

export function mediaURL(signalId, path) {
  if (!path) return '';
  if (String(path).startsWith('/media/')) return path;
  const file = String(path).split('/').pop();
  return `/media/signals/${signalId}/${file}`;
}

function qs(params = {}) {
  const sp = new URLSearchParams();
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== null && String(v).trim() !== '') sp.set(k, v);
  });
  const s = sp.toString();
  return s ? `?${s}` : '';
}

function parseEventBlock(block) {
  const lines = block.split('\n');
  let event = 'message';
  const dataLines = [];
  for (const line of lines) {
    if (line.startsWith('event:')) event = line.slice(6).trim();
    else if (line.startsWith('data:')) dataLines.push(line.slice(5).trim());
  }
  if (!dataLines.length) return null;
  try {
    return { event, data: JSON.parse(dataLines.join('\n')) };
  } catch {
    return null;
  }
}

// subscribeSignalStream membuka SSE via fetch (mendukung header Authorization)
// dan otomatis reconnect sampai fungsi cleanup dipanggil.
export function subscribeSignalStream(path, onEvent, onStatus) {
  let stopped = false;
  let controller = null;
  let retryTimer = null;

  const run = async () => {
    if (stopped) return;
    controller = new AbortController();
    const headers = { Accept: 'text/event-stream' };
    const token = getToken();
    if (token) headers.Authorization = `Bearer ${token}`;
    try {
      const resp = await fetch(path, { headers, signal: controller.signal });
      if (!resp.ok || !resp.body) throw new Error(`stream http ${resp.status}`);
      onStatus?.('connected');
      const reader = resp.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';
      for (;;) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        let idx = buffer.indexOf('\n\n');
        while (idx !== -1) {
          const block = buffer.slice(0, idx);
          buffer = buffer.slice(idx + 2);
          const evt = parseEventBlock(block);
          if (evt) onEvent?.(evt);
          idx = buffer.indexOf('\n\n');
        }
      }
    } catch (err) {
      if (!stopped) onStatus?.('reconnecting');
    }
    if (!stopped) {
      retryTimer = window.setTimeout(run, 3000);
    }
  };

  run();
  return () => {
    stopped = true;
    if (retryTimer) window.clearTimeout(retryTimer);
    controller?.abort();
  };
}

export const publicApi = {
  live: (params) => rawFetch(`/api/public/signals${qs(params)}`, {}, { root: true }),
  history: (params) => rawFetch(`/api/public/signals/history${qs(params)}`, {}, { root: true }),
  stats: (params) => rawFetch(`/api/public/signals/stats${qs(params)}`, {}, { root: true }),
  detail: (id) => rawFetch(`/api/public/signals/${id}`, {}, { root: true })
};

export const signalApi = {
  adminList: (params) => apiRequest(`/admin/signals${qs(params)}`),
  adminStats: (params) => apiRequest(`/admin/signals/stats${qs(params)}`),
  adminDetail: (id) => apiRequest(`/admin/signals/${id}`),
  adminRevisions: (id) => apiRequest(`/admin/signals/${id}/revisions`),
  adminCancel: (id) => apiRequest(`/admin/signals/${id}/cancel`, { method: 'POST' }),
  memberList: (params) => apiRequest(`/me/signals${qs(params)}`),
  memberStats: (params) => apiRequest(`/me/signals/stats${qs(params)}`),
  memberDetail: (id) => apiRequest(`/me/signals/${id}`)
};

export const telegramApi = {
  status: () => apiRequest('/admin/telegram/status')
};

export const billingApi = {
  create: (formData) => apiRequest('/me/payments', { method: 'POST', body: formData }),
  listMine: () => apiRequest('/me/payments'),
  inviteInfo: () => apiRequest('/me/invite'),
  adminList: (params) => apiRequest(`/admin/payments${qs(params)}`),
  adminGet: (id) => apiRequest(`/admin/payments/${id}`),
  adminApprove: (id) => apiRequest(`/admin/payments/${id}/approve`, { method: 'POST' }),
  adminReject: (id, reason) => apiRequest(`/admin/payments/${id}/reject`, { method: 'POST', body: { reason } }),
  proofBlob: (id) => fetchBlob(`/admin/payments/${id}/proof`)
};

export const positionsApi = {
  byAccount: (accountId) => apiRequest(`/me/mt5-accounts/${accountId}/positions`)
};

export const bridgeApi = {
  adminList: () => apiRequest('/admin/bridges'),
  get: (accountId) => apiRequest(`/metatrader/accounts/${accountId}/bridge`),
  create: (accountId, payload) => apiRequest(`/metatrader/accounts/${accountId}/bridge`, { method: 'POST', body: payload }),
  update: (accountId, payload) => apiRequest(`/metatrader/accounts/${accountId}/bridge`, { method: 'PUT', body: payload }),
  remove: (accountId) => apiRequest(`/metatrader/accounts/${accountId}/bridge`, { method: 'DELETE' }),
  rotateKey: (accountId) => apiRequest(`/metatrader/accounts/${accountId}/bridge/rotate-key`, { method: 'POST' }),
  envBlob: (accountId) => fetchBlob(`/metatrader/accounts/${accountId}/bridge/env`),
  status: (accountId) => apiRequest(`/metatrader/accounts/${accountId}/bridge/status`),
  balance: (accountId) => apiRequest(`/metatrader/accounts/${accountId}/bridge/balance`)
};

export const auditApi = {
  list: (params) => apiRequest(`/admin/audit-logs${qs(params)}`)
};

export const runtimeApi = {
  get: () => apiRequest('/admin/runtime')
};

export const orchestratorApi = {
  status: () => apiRequest('/admin/orchestrator/status'),
  listVps: () => apiRequest('/admin/orchestrator/vps'),
  createVps: (payload) => apiRequest('/admin/orchestrator/vps', { method: 'POST', body: payload }),
  agentConfig: (vpsId, installDir) =>
    apiRequest(`/admin/orchestrator/vps/${encodeURIComponent(vpsId)}/agent-config${qs({ install_dir: installDir })}`),
  getVps: (vpsId) => apiRequest(`/admin/orchestrator/vps/${encodeURIComponent(vpsId)}`),
  deleteVps: (vpsId) => apiRequest(`/admin/orchestrator/vps/${encodeURIComponent(vpsId)}`, { method: 'DELETE' }),
  deleteVpsBridge: (vpsId, installDir) =>
    apiRequest(`/admin/orchestrator/vps/${encodeURIComponent(vpsId)}/bridge${qs({ install_dir: installDir })}`, { method: 'DELETE' }),
  getVpsEnv: (vpsId) => apiRequest(`/admin/orchestrator/vps/${encodeURIComponent(vpsId)}/env`),
  rotateToken: (vpsId) => apiRequest(`/admin/orchestrator/vps/${encodeURIComponent(vpsId)}/rotate-token`, { method: 'POST' }),
  uploadEnv: (vpsId, payload) =>
    apiRequest(`/admin/orchestrator/vps/${encodeURIComponent(vpsId)}/upload-env`, { method: 'POST', body: payload }),
  vpsPorts: (vpsId, params) => apiRequest(`/admin/orchestrator/vps/${encodeURIComponent(vpsId)}/ports${qs(params)}`),
  installAccount: (accountId, payload) =>
    apiRequest(`/admin/orchestrator/mt5-accounts/${encodeURIComponent(accountId)}/install`, { method: 'POST', body: payload }),
  listInstalls: (params) => apiRequest(`/admin/orchestrator/installs${qs(params)}`),
  createInstall: (payload) => apiRequest('/admin/orchestrator/installs', { method: 'POST', body: payload }),
  getInstall: (jobId) => apiRequest(`/admin/orchestrator/installs/${encodeURIComponent(jobId)}`),
  getInstallEvents: (jobId) => apiRequest(`/admin/orchestrator/installs/${encodeURIComponent(jobId)}/events`),
  getInstallEnv: (jobId) => apiRequest(`/admin/orchestrator/installs/${encodeURIComponent(jobId)}/env`),
  manifest: () => apiRequest('/admin/orchestrator/artifacts/manifest'),
  buildArtifacts: (force = false) => apiRequest(`/admin/orchestrator/artifacts/build?force=${force ? 'true' : 'false'}`, { method: 'POST' })
};

export const adminPositionsApi = {
  list: (params) => apiRequest(`/admin/positions${qs(params)}`)
};

bridgeApi.memberHealth = (accountId) => apiRequest(`/me/mt5-accounts/${accountId}/bridge-health`);
bridgeApi.memberAccount = (accountId) => apiRequest(`/me/mt5-accounts/${accountId}/bridge-account`);

positionsApi.logs = (accountId, positionId) => apiRequest(`/me/mt5-accounts/${accountId}/positions/${positionId}/logs`);
positionsApi.reconcile = (accountId) => apiRequest(`/me/mt5-accounts/${accountId}/bridge-reconcile`, { method: 'POST' });
positionsApi.reconcilePosition = (accountId, positionId) =>
  apiRequest(`/me/mt5-accounts/${accountId}/positions/${positionId}/reconcile`, { method: 'POST' });
adminPositionsApi.logs = (positionId) => apiRequest(`/admin/positions/${positionId}/logs`);
adminPositionsApi.reconcilePosition = (positionId) => apiRequest(`/admin/positions/${positionId}/reconcile`, { method: 'POST' });
