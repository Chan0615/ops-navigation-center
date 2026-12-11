import axios from 'axios'

const request = axios.create({ baseURL: '/api/v1', timeout: 15000 })
request.interceptors.request.use((config) => { const user = localStorage.getItem('ops_nav_user'); if (user) config.headers['X-User-Name'] = user; return config })
request.interceptors.response.use(
  (response) => response,
  (error) => {
    const data = error?.response?.data
    const message = data?.error || data?.message || (error as Error).message || '请求失败'
    return Promise.reject(new Error(message))
  }
)
export type SystemItem = { id: number; name: string; url: string; icon_url: string; description: string; owner_name: string; group_name: string; category_id?: number | null; visibility: string; status: string; is_favorite: boolean; tags: string[] }
export type UserItem = { id: number; username: string; display_name: string; role: string; created_at: string }
export const systemsApi = {
  list(params?: Record<string, string>) { return request.get<SystemItem[]>('/systems', { params }) },
  groups() { return request.get<string[]>('/groups') },
  create(data: Omit<SystemItem, 'id' | 'is_favorite'>) { return request.post('/systems', data) },
  update(id: number, data: Omit<SystemItem, 'id' | 'is_favorite'>) { return request.put(`/systems/${id}`, data) },
  remove(id: number) { return request.delete(`/systems/${id}`) },
  favorite(id: number) { return request.post(`/systems/${id}/favorite`) },
  unfavorite(id: number) { return request.delete(`/systems/${id}/favorite`) },
  uploadIcon(file: File) { const formData = new FormData(); formData.append('file', file); return request.post<{ url: string }>('/upload', formData) },
}
export const usersApi = {
  list() { return request.get<UserItem[]>('/users') },
  updateRole(id: number, role: string) { return request.put(`/users/${id}`, { role }) },
}
export const authApi = { login(data: { username: string; password: string }) { return request.post<{ username: string; role: string }>('/auth/login', data) } }
