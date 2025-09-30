'use client';

import { useEffect, useState } from 'react';
import { grpcClient, ChainBalance } from '@/lib/grpc-client';
import { supportedChains, formatAddress } from '@/lib/web3';

interface MultiChainBalanceProps {
  address: string;
  tokenSymbol?: string;
}

export default function MultiChainBalance({ address, tokenSymbol }: MultiChainBalanceProps) {
  const [balances, setBalances] = useState<ChainBalance[]>([]);
  const [totalValue, setTotalValue] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!address) return;

    const fetchBalances = async () => {
      try {
        setLoading(true);
        setError(null);

        const chainIds = supportedChains.map(chain => chain.id);
        const response = await grpcClient.getMultiChainBalance(
          address,
          chainIds,
          tokenSymbol
        );

        setBalances(response.balances);
        setTotalValue(response.totalValueUsd);
      } catch (err) {
        setError('Failed to load balances');
        console.error(err);
      } finally {
        setLoading(false);
      }
    };

    fetchBalances();

    // Refresh every 30 seconds
    const interval = setInterval(fetchBalances, 30000);
    return () => clearInterval(interval);
  }, [address, tokenSymbol]);

  if (loading) {
    return (
      <div className="bg-white rounded-lg shadow p-6">
        <div className="animate-pulse">
          <div className="h-8 bg-gray-200 rounded w-1/4 mb-4"></div>
          <div className="space-y-3">
            <div className="h-16 bg-gray-200 rounded"></div>
            <div className="h-16 bg-gray-200 rounded"></div>
            <div className="h-16 bg-gray-200 rounded"></div>
          </div>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-white rounded-lg shadow p-6">
        <div className="text-red-600">{error}</div>
      </div>
    );
  }

  return (
    <div className="bg-white rounded-lg shadow">
      {/* Header */}
      <div className="px-6 py-4 border-b border-gray-200">
        <h2 className="text-xl font-semibold text-gray-900">
          Multi-Chain Balances
        </h2>
        <p className="text-sm text-gray-500 mt-1">
          {formatAddress(address)}
        </p>
      </div>

      {/* Total Value */}
      <div className="px-6 py-6 bg-gradient-to-r from-blue-50 to-indigo-50 border-b border-gray-200">
        <div className="text-sm text-gray-600 font-medium">Total Portfolio Value</div>
        <div className="text-4xl font-bold text-gray-900 mt-2">
          ${totalValue.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
        </div>
        <div className="text-sm text-gray-500 mt-1">
          Across {balances.length} chain{balances.length !== 1 ? 's' : ''}
        </div>
      </div>

      {/* Per-Chain Balances */}
      <div className="divide-y divide-gray-200">
        {balances.length === 0 ? (
          <div className="px-6 py-8 text-center text-gray-500">
            No balances found on any chain
          </div>
        ) : (
          balances.map((balance) => {
            const chain = supportedChains.find(c => c.id === balance.chainId);
            return (
              <div key={balance.chainId} className="px-6 py-4 hover:bg-gray-50">
                <div className="flex items-center justify-between">
                  <div className="flex items-center space-x-3">
                    <div className="text-3xl">{chain?.icon || '🔗'}</div>
                    <div>
                      <div className="font-semibold text-gray-900">
                        {chain?.name || balance.chainId}
                      </div>
                      <div className="text-sm text-gray-500">
                        {(balance.balance / Math.pow(10, balance.decimals)).toFixed(4)} {tokenSymbol || 'tokens'}
                      </div>
                    </div>
                  </div>
                  <div className="text-right">
                    <div className="font-semibold text-gray-900">
                      ${balance.valueUsd.toFixed(2)}
                    </div>
                    <div className="text-sm text-gray-500">
                      {((balance.valueUsd / totalValue) * 100).toFixed(1)}%
                    </div>
                  </div>
                </div>
                {balance.tokenAddress && (
                  <div className="mt-2 text-xs text-gray-400">
                    Token: {formatAddress(balance.tokenAddress)}
                  </div>
                )}
              </div>
            );
          })
        )}
      </div>
    </div>
  );
}
