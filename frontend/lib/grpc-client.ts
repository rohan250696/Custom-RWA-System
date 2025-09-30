// gRPC-Web Client for RWA System
// This connects to the backend gRPC services via gRPC-Web proxy

export interface BlockchainEvent {
  chain: string;
  chainType: string;
  eventType: string;
  contractAddress: string;
  txHash: string;
  blockNumber: number;
  fromAddress: string;
  toAddress: string;
  amount: number;
  timestamp: number;
  metadata: Record<string, string>;
}

export interface ChainBalance {
  chainId: string;
  tokenAddress: string;
  balance: number;
  decimals: number;
  valueUsd: number;
}

export interface MultiChainBalanceResponse {
  balances: ChainBalance[];
  totalValueUsd: number;
}

export interface ChainInfo {
  chainId: string;
  chainName: string;
  chainType: string;
  rpcUrl: string;
  explorerUrl: string;
  nativeCurrency: string;
  isTestnet: boolean;
  supportsSmartContracts: boolean;
  supportedStandards: string[];
}

class GRPCClient {
  private baseUrl: string;

  constructor() {
    this.baseUrl = process.env.NEXT_PUBLIC_GRPC_URL || 'http://localhost:8080';
  }

  // Get supported chains
  async getSupportedChains(): Promise<ChainInfo[]> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/chains`, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
        },
      });

      if (!response.ok) {
        throw new Error(`Failed to fetch chains: ${response.statusText}`);
      }

      const data = await response.json();
      return data.chains || [];
    } catch (error) {
      console.error('Error fetching supported chains:', error);
      return [];
    }
  }

  // Get multi-chain balance
  async getMultiChainBalance(
    address: string,
    chainIds: string[],
    tokenSymbol?: string
  ): Promise<MultiChainBalanceResponse> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/balance/multi-chain`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          address,
          chain_ids: chainIds,
          token_symbol: tokenSymbol,
        }),
      });

      if (!response.ok) {
        throw new Error(`Failed to fetch balances: ${response.statusText}`);
      }

      const data = await response.json();
      return data;
    } catch (error) {
      console.error('Error fetching multi-chain balance:', error);
      return { balances: [], totalValueUsd: 0 };
    }
  }

  // Stream events from multiple chains
  streamMultiChainEvents(
    chainIds: string[],
    eventTypes: string[],
    onEvent: (event: BlockchainEvent) => void,
    onError?: (error: Error) => void
  ): () => void {
    // Using Server-Sent Events (SSE) as a fallback to gRPC-Web streaming
    const eventSource = new EventSource(
      `${this.baseUrl}/api/v1/events/stream?` +
      `chains=${chainIds.join(',')}&types=${eventTypes.join(',')}`
    );

    eventSource.onmessage = (e) => {
      try {
        const event = JSON.parse(e.data);
        onEvent(event);
      } catch (error) {
        console.error('Error parsing event:', error);
      }
    };

    eventSource.onerror = (error) => {
      console.error('EventSource error:', error);
      if (onError) {
        onError(new Error('Stream connection error'));
      }
    };

    // Return cleanup function
    return () => {
      eventSource.close();
    };
  }

  // Deploy token across multiple chains
  async deployTokenMultiChain(
    chains: string[],
    tokenData: {
      name: string;
      symbol: string;
      totalSupply: number;
      decimals: number;
    }
  ): Promise<Record<string, { tokenAddress: string; txHash: string }>> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/tokens/deploy-multi`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${localStorage.getItem('auth_token')}`,
        },
        body: JSON.stringify({
          chains,
          ...tokenData,
        }),
      });

      if (!response.ok) {
        throw new Error(`Failed to deploy tokens: ${response.statusText}`);
      }

      const data = await response.json();
      return data.deployments || {};
    } catch (error) {
      console.error('Error deploying multi-chain tokens:', error);
      throw error;
    }
  }

  // Register custom chain
  async registerCustomChain(chainInfo: {
    chainId: string;
    rpcEndpoint: string;
    chainName: string;
    nativeCurrency: string;
    explorerUrl?: string;
  }): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/chains/register`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${localStorage.getItem('auth_token')}`,
        },
        body: JSON.stringify(chainInfo),
      });

      if (!response.ok) {
        throw new Error(`Failed to register chain: ${response.statusText}`);
      }

      const data = await response.json();
      return data.success || false;
    } catch (error) {
      console.error('Error registering custom chain:', error);
      return false;
    }
  }
}

// Export singleton instance
export const grpcClient = new GRPCClient();

// Export types
export type {
  GRPCClient,
};
