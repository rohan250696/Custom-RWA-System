import { create } from 'zustand';

interface User {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  kyc_status: string;
  wallet_evm?: string;
  wallet_solana?: string;
  wallet_cosmos?: string;
}

interface AuthState {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  login: (token: string, user: User) => void;
  logout: () => void;
  updateUser: (user: User) => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  token: null,
  isAuthenticated: false,
  login: (token, user) => {
    localStorage.setItem('auth_token', token);
    set({ token, user, isAuthenticated: true });
  },
  logout: () => {
    localStorage.removeItem('auth_token');
    set({ token: null, user: null, isAuthenticated: false });
  },
  updateUser: (user) => set({ user }),
}));

interface Asset {
  id: string;
  name: string;
  description: string;
  asset_type: string;
  valuation: number;
  currency: string;
  status: string;
}

interface AssetState {
  assets: Asset[];
  selectedAsset: Asset | null;
  setAssets: (assets: Asset[]) => void;
  addAsset: (asset: Asset) => void;
  selectAsset: (asset: Asset | null) => void;
}

export const useAssetStore = create<AssetState>((set) => ({
  assets: [],
  selectedAsset: null,
  setAssets: (assets) => set({ assets }),
  addAsset: (asset) => set((state) => ({ assets: [...state.assets, asset] })),
  selectAsset: (asset) => set({ selectedAsset: asset }),
}));
