import { http, createConfig } from 'wagmi';
import { mainnet, polygon, sepolia, arbitrum, optimism, bsc } from 'wagmi/chains';

// Simple Wagmi configuration without problematic connectors
export const wagmiConfig = createConfig({
  chains: [mainnet, polygon, bsc, arbitrum, optimism, sepolia],
  transports: {
    [mainnet.id]: http(),
    [polygon.id]: http(),
    [bsc.id]: http(),
    [arbitrum.id]: http(),
    [optimism.id]: http(),
    [sepolia.id]: http(),
  },
  ssr: true,
});

// Multi-Chain configuration with metadata
export interface ChainConfig {
  id: string;
  name: string;
  icon: string;
  type: 'evm' | 'solana' | 'cosmos' | 'custom';
  nativeCurrency: string;
  explorer: string;
  rpcUrl?: string;
  chainId?: number;
  testnet?: boolean;
}

export const supportedChains: ChainConfig[] = [
  {
    id: 'ethereum',
    name: 'Ethereum',
    icon: '⟠',
    type: 'evm',
    nativeCurrency: 'ETH',
    explorer: 'https://etherscan.io',
    chainId: 1,
  },
  {
    id: 'polygon',
    name: 'Polygon',
    icon: '⬡',
    type: 'evm',
    nativeCurrency: 'MATIC',
    explorer: 'https://polygonscan.com',
    chainId: 137,
  },
  {
    id: 'bsc',
    name: 'BNB Chain',
    icon: '💎',
    type: 'evm',
    nativeCurrency: 'BNB',
    explorer: 'https://bscscan.com',
    chainId: 56,
  },
  {
    id: 'arbitrum',
    name: 'Arbitrum',
    icon: '🔷',
    type: 'evm',
    nativeCurrency: 'ETH',
    explorer: 'https://arbiscan.io',
    chainId: 42161,
  },
  {
    id: 'optimism',
    name: 'Optimism',
    icon: '🔴',
    type: 'evm',
    nativeCurrency: 'ETH',
    explorer: 'https://optimistic.etherscan.io',
    chainId: 10,
  },
  {
    id: 'solana',
    name: 'Solana',
    icon: '◎',
    type: 'solana',
    nativeCurrency: 'SOL',
    explorer: 'https://explorer.solana.com',
    rpcUrl: 'https://api.mainnet-beta.solana.com',
  },
];

// Get chain by ID
export const getChainById = (chainId: string): ChainConfig | undefined => {
  return supportedChains.find(chain => chain.id === chainId);
};

// Get EVM chains only
export const getEVMChains = (): ChainConfig[] => {
  return supportedChains.filter(chain => chain.type === 'evm');
};

// Get non-EVM chains
export const getNonEVMChains = (): ChainConfig[] => {
  return supportedChains.filter(chain => chain.type !== 'evm');
};

// Asset types
export const assetTypes = [
  { value: 'real_estate', label: 'Real Estate' },
  { value: 'commodity', label: 'Commodity' },
  { value: 'art', label: 'Art & Collectibles' },
  { value: 'vehicle', label: 'Vehicle' },
  { value: 'equipment', label: 'Equipment' },
  { value: 'other', label: 'Other' },
];

// Format address for display
export const formatAddress = (address: string) => {
  if (!address) return '';
  return `${address.slice(0, 6)}...${address.slice(-4)}`;
};

// Format currency
export const formatCurrency = (amount: number, currency: string = 'USD') => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency,
  }).format(amount);
};

// Format token amount
export const formatTokenAmount = (amount: number, decimals: number = 18) => {
  return (amount / Math.pow(10, decimals)).toFixed(4);
};
