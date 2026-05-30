import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8080/api',
  withCredentials: true,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  async (error) => {
    if (error.response?.status === 401 && !error.config._retry) {
      error.config._retry = true
      try {
        const { data } = await axios.post(
          `${api.defaults.baseURL}/auth/refresh`,
          {},
          { withCredentials: true },
        )
        localStorage.setItem('access_token', data.access_token)
        error.config.headers.Authorization = `Bearer ${data.access_token}`
        return api(error.config)
      } catch {
        localStorage.removeItem('access_token')
        window.location.href = '/login'
      }
    }
    return Promise.reject(error)
  },
)

export default api

export const auth = {
  register: (data: { email: string; username: string; password: string }) =>
    api.post('/auth/register', data),
  login: (data: { email: string; password: string }) =>
    api.post('/auth/login', data),
  logout: () => api.post('/auth/logout'),
  refresh: () => api.post('/auth/refresh'),
}

export const users = {
  me: () => api.get('/users/me'),
  update: (data: any) => api.put('/users/me', data),
}

export const healthLogs = {
  create: (data: any) => api.post('/health-logs', data),
  list: (params?: any) => api.get('/health-logs', { params }),
  update: (id: string, data: any) => api.put(`/health-logs/${id}`, data),
  delete: (id: string) => api.delete(`/health-logs/${id}`),
  chart: (params: { metric: string; granularity: string; from: string; to: string }) =>
    api.get('/health-logs/chart', { params }),
}

export const calculators = {
  bmi: (weight_kg: number, height_cm: number) =>
    api.get('/calculators/bmi', { params: { weight_kg, height_cm } }),
  bmr: () => api.get('/calculators/bmr'),
  tdee: (goal?: string) => api.get('/calculators/tdee', { params: { goal } }),
}

export const xray = {
  upload: (file: File) => {
    const form = new FormData()
    form.append('file', file)
    return api.post('/xray/upload', form)
  },
  status: (jobId: string) => api.get(`/xray/status/${jobId}`),
}

export const nutrition = {
  recommend: (goal?: string) =>
    api.post('/nutrition/recommend', {}, { params: { goal } }),
}
