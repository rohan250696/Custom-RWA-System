import axios from 'axios';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1';

// Create axios instance
const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add auth token to requests
apiClient.interceptors.request.use((config) => {
  const token = localStorage.getItem('auth_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Handle response errors
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Token expired or invalid
      localStorage.removeItem('auth_token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// Auth APIs
export const authAPI = {
  register: async (data: {
    email: string;
    password: string;
    first_name: string;
    last_name: string;
  }) => {
    const response = await apiClient.post('/auth/register', data);
    return response.data;
  },

  login: async (data: { email: string; password: string }) => {
    const response = await apiClient.post('/auth/login', data);
    return response.data;
  },

  getProfile: async () => {
    const response = await apiClient.get('/profile');
    return response.data;
  },

  updateProfile: async (data: any) => {
    const response = await apiClient.put('/profile', data);
    return response.data;
  },
};

// Asset APIs
export const assetAPI = {
  createAsset: async (data: {
    name: string;
    description: string;
    asset_type: string;
    valuation: number;
    currency: string;
    documents_hash?: string;
  }) => {
    const response = await apiClient.post('/assets', data);
    return response.data;
  },

  getAsset: async (id: string) => {
    const response = await apiClient.get(`/assets/${id}`);
    return response.data;
  },

  listAssets: async () => {
    const response = await apiClient.get('/assets');
    return response.data;
  },
};

// Transaction APIs
export const transactionAPI = {
  tokenizeAsset: async (data: {
    asset_id: string;
    chain: string;
    name: string;
    symbol: string;
    total_supply: number;
    decimals: number;
    recipient_address: string;
  }) => {
    const response = await apiClient.post('/transactions/tokenize', data);
    return response.data;
  },

  transferToken: async (data: {
    chain: string;
    token_address: string;
    from_address: string;
    to_address: string;
    amount: number;
  }) => {
    const response = await apiClient.post('/transactions/transfer', data);
    return response.data;
  },

  getBalance: async (params: {
    chain: string;
    token_address: string;
    address: string;
  }) => {
    const response = await apiClient.get('/transactions/balance', { params });
    return response.data;
  },
};

export default apiClient;
