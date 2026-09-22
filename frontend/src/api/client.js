import axios from 'axios';

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Interceptor to inject active Tenant and Role
api.interceptors.request.use((config) => {
  const currentRole = localStorage.getItem('activeRole') || 'Super Admin';
  const currentTenant = localStorage.getItem('activeTenant') || 't-cbi-corp';
  config.headers['X-User-Role'] = currentRole;
  config.headers['X-Tenant-ID'] = currentTenant;
  return config;
});

export default api;
