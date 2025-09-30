'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAccount } from 'wagmi';
import { useAuthStore, useAssetStore } from '@/lib/store';
import { assetAPI } from '@/lib/api';
import { formatCurrency } from '@/lib/web3';
import Navbar from '@/components/Navbar';
import MultiChainBalance from '@/components/MultiChainBalance';
import LiveEventStream from '@/components/LiveEventStream';

export default function Dashboard() {
  const router = useRouter();
  const { isAuthenticated, user } = useAuthStore();
  const { assets, setAssets } = useAssetStore();
  const { address: evmAddress } = useAccount();
  const [loading, setLoading] = useState(true);
  const [showMultiChain, setShowMultiChain] = useState(false);

  useEffect(() => {
    if (!isAuthenticated) {
      router.push('/login');
      return;
    }

    loadAssets();
  }, [isAuthenticated]);

  const loadAssets = async () => {
    try {
      const data = await assetAPI.listAssets();
      setAssets(data.assets || []);
    } catch (error) {
      console.error('Failed to load assets:', error);
    } finally {
      setLoading(false);
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'approved':
        return 'bg-green-100 text-green-800';
      case 'pending':
        return 'bg-yellow-100 text-yellow-800';
      case 'rejected':
        return 'bg-red-100 text-red-800';
      case 'tokenized':
        return 'bg-blue-100 text-blue-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar />
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900">Dashboard</h1>
          <p className="text-gray-600 mt-2">
            Welcome back, {user?.first_name}! Manage your tokenized assets.
          </p>
        </div>

        {/* Stats */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
          <div className="bg-white p-6 rounded-lg shadow">
            <div className="text-gray-500 text-sm font-medium">Total Assets</div>
            <div className="text-3xl font-bold text-gray-900 mt-2">
              {assets.length}
            </div>
          </div>
          <div className="bg-white p-6 rounded-lg shadow">
            <div className="text-gray-500 text-sm font-medium">Tokenized</div>
            <div className="text-3xl font-bold text-blue-600 mt-2">
              {assets.filter((a) => a.status === 'tokenized').length}
            </div>
          </div>
          <div className="bg-white p-6 rounded-lg shadow">
            <div className="text-gray-500 text-sm font-medium">Pending</div>
            <div className="text-3xl font-bold text-yellow-600 mt-2">
              {assets.filter((a) => a.status === 'pending').length}
            </div>
          </div>
          <div className="bg-white p-6 rounded-lg shadow">
            <div className="text-gray-500 text-sm font-medium">Total Value</div>
            <div className="text-3xl font-bold text-green-600 mt-2">
              {formatCurrency(
                assets.reduce((sum, a) => sum + a.valuation, 0)
              )}
            </div>
          </div>
        </div>

        {/* Actions */}
        <div className="flex gap-4 mb-8">
          <button
            onClick={() => router.push('/assets/create')}
            className="px-6 py-3 bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-700 transition-colors"
          >
            + Create New Asset
          </button>
          <button
            onClick={() => router.push('/tokenize')}
            className="px-6 py-3 bg-green-600 text-white rounded-lg font-semibold hover:bg-green-700 transition-colors"
          >
            ⚡ Tokenize Asset
          </button>
          <button
            onClick={() => setShowMultiChain(!showMultiChain)}
            className="px-6 py-3 bg-purple-600 text-white rounded-lg font-semibold hover:bg-purple-700 transition-colors"
          >
            🌐 {showMultiChain ? 'Hide' : 'Show'} Multi-Chain View
          </button>
        </div>

        {/* Multi-Chain View */}
        {showMultiChain && evmAddress && (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-8 mb-8">
            <MultiChainBalance address={evmAddress} />
            <LiveEventStream />
          </div>
        )}

        {/* Assets List */}
        <div className="bg-white rounded-lg shadow">
          <div className="px-6 py-4 border-b border-gray-200">
            <h2 className="text-xl font-semibold text-gray-900">Your Assets</h2>
          </div>
          <div className="divide-y divide-gray-200">
            {loading ? (
              <div className="p-6 text-center text-gray-500">Loading...</div>
            ) : assets.length === 0 ? (
              <div className="p-6 text-center text-gray-500">
                No assets yet. Create your first asset to get started!
              </div>
            ) : (
              assets.map((asset) => (
                <div
                  key={asset.id}
                  className="p-6 hover:bg-gray-50 cursor-pointer"
                  onClick={() => router.push(`/assets/${asset.id}`)}
                >
                  <div className="flex justify-between items-start">
                    <div>
                      <h3 className="text-lg font-semibold text-gray-900">
                        {asset.name}
                      </h3>
                      <p className="text-gray-600 mt-1">{asset.description}</p>
                      <div className="flex gap-4 mt-2 text-sm text-gray-500">
                        <span>Type: {asset.asset_type}</span>
                        <span>
                          Value: {formatCurrency(asset.valuation, asset.currency)}
                        </span>
                      </div>
                    </div>
                    <span
                      className={`px-3 py-1 rounded-full text-sm font-medium ${getStatusColor(
                        asset.status
                      )}`}
                    >
                      {asset.status}
                    </span>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
