const BASE_URL = (import.meta.env.VITE_API_URL || '').replace(/\/$/, '');

export class ApiError extends Error {
  constructor(message, status) {
    super(message);
    this.status = status;
  }
}

async function apiRequest(path, { method = 'GET', data } = {}) {
  let response;
  try {
    response = await fetch(`${BASE_URL}${path}`, {
      method,
      headers: data !== undefined ? { 'Content-Type': 'application/json' } : undefined,
      body: data !== undefined ? JSON.stringify(data) : undefined,
    });
  } catch {
    throw new ApiError('Sunucuya ulaşılamadı.', 0);
  }

  const body = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new ApiError(body.error || `İstek başarısız (${response.status})`, response.status);
  }
  return body;
}

export const api = {
  listSites: () => apiRequest('/api/sites'),
  getSite: (id) => apiRequest(`/api/sites/${id}`),
  createSite: (data) => apiRequest('/api/sites', { method: 'POST', data }),
  updateSite: (id, data) => apiRequest(`/api/sites/${id}`, { method: 'PATCH', data }),
  deleteSite: (id) => apiRequest(`/api/sites/${id}`, { method: 'DELETE' }),
  getSiteHistory: (siteId) => apiRequest(`/api/list/${siteId}`),
  getChange: (id) => apiRequest(`/api/changes/${id}`),
  retryChange: (id) => apiRequest(`/api/changes/${id}/retry`, { method: 'POST' }),
};
