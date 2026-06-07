import axios from 'axios'

const api = axios.create({ baseURL: '/api' })

api.interceptors.request.use(cfg => {
  const token = localStorage.getItem('token')
  if (token) cfg.headers.Authorization = `Bearer ${token}`
  return cfg
})

api.interceptors.response.use(
  r => r,
  err => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(err)
  }
)

export const authAPI = {
  register: (data) => api.post('/auth/register', data),
  login: (data) => api.post('/auth/login', data),
}

export const productsAPI = {
  getAll: () => api.get('/products'),
  getByID: (id) => api.get(`/products/${id}`),
}

export const ordersAPI = {
  create: (items) => api.post('/orders', { items }),
  getAll: () => api.get('/orders'),
  getByID: (id) => api.get(`/orders/${id}`),
}

export const adminAPI = {
  getUsers: () => api.get('/admin/users'),
  addBalance: (id, amount) => api.post(`/admin/users/${id}/balance`, { amount }),
  getOrders: () => api.get('/admin/orders'),
  updateOrderStatus: (id, status) => api.put(`/admin/orders/${id}/status`, { status }),
  createProduct: (data) => api.post('/admin/products', data),
  updateProduct: (id, data) => api.put(`/admin/products/${id}`, data),
  deleteProduct: (id) => api.delete(`/admin/products/${id}`),
}

export default api
