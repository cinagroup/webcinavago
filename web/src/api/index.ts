import axios from 'axios'

const API_BASE = '/api/v1'

// 创建 axios 实例
const api = axios.create({
  baseURL: API_BASE,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器 - 添加 session
api.interceptors.request.use((config) => {
  const sessionId = localStorage.getItem('session_id')
  if (sessionId) {
    config.headers['X-Session-ID'] = sessionId
  }
  return config
})

// 响应拦截器 - 处理错误
api.interceptors.response.use(
  (response) => {
    if (response.data.success) {
      return response.data.data
    }
    return Promise.reject(new Error(response.data.error || '请求失败'))
  },
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('session_id')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

// 认证相关
export const auth = {
  login: (username: string, password: string) =>
    axios.post(`${API_BASE}/login`, { username, password }),
  
  logout: () => api.post('/logout'),
  
  getUser: () => api.get('/user'),
  
  changePassword: (oldPassword: string, newPassword: string) =>
    api.put('/user/password', { old_password: oldPassword, new_password: newPassword }),
}

// 主机相关
export const host = {
  getInfo: () => api.get('/host'),
}

// 虚拟机相关
export const vms = {
  list: () => api.get('/vms'),
  
  get: (id: string) => api.get(`/vms/${id}`),
  
  create: (config: any) => api.post('/vms', config),
  
  update: (id: string, config: any) => api.put(`/vms/${id}`, config),
  
  delete: (id: string, removeFiles?: boolean) =>
    api.delete(`/vms/${id}`, { params: { removeFiles } }),
  
  start: (id: string) => api.post(`/vms/${id}/start`),
  
  stop: (id: string, force?: boolean) =>
    api.post(`/vms/${id}/stop`, null, { params: { force } }),
  
  reset: (id: string) => api.post(`/vms/${id}/reset`),
  
  pause: (id: string) => api.post(`/vms/${id}/pause`),
  
  resume: (id: string) => api.post(`/vms/${id}/resume`),
  
  save: (id: string) => api.post(`/vms/${id}/save`),
  
  clone: (id: string, config: any) => api.post(`/vms/${id}/clone`, config),
}

// 快照相关
export const snapshots = {
  list: (vmId: string) => api.get(`/vms/${vmId}/snapshots`),
  
  create: (vmId: string, name: string, description: string) =>
    api.post(`/vms/${vmId}/snapshots`, { name, description }),
  
  delete: (vmId: string, snapshotId: string) =>
    api.delete(`/vms/${vmId}/snapshots/${snapshotId}`),
  
  restore: (vmId: string, snapshotId: string) =>
    api.post(`/vms/${vmId}/snapshots/${snapshotId}/restore`),
}

// 操作系统类型
export const osTypes = {
  list: () => api.get('/os-types'),
}

export default api
