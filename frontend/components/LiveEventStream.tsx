'use client';

import { useEffect, useState } from 'react';
import { grpcClient, BlockchainEvent } from '@/lib/grpc-client';
import { supportedChains, formatAddress } from '@/lib/web3';

interface LiveEventStreamProps {
  chainIds?: string[];
  eventTypes?: string[];
  maxEvents?: number;
}

export default function LiveEventStream({ 
  chainIds = ['ethereum', 'polygon', 'bsc', 'solana'],
  eventTypes = ['mint', 'burn', 'transfer'],
  maxEvents = 50,
}: LiveEventStreamProps) {
  const [events, setEvents] = useState<BlockchainEvent[]>([]);
  const [isConnected, setIsConnected] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setIsConnected(true);
    setError(null);

    const cleanup = grpcClient.streamMultiChainEvents(
      chainIds,
      eventTypes,
      (event) => {
        setEvents(prev => [event, ...prev].slice(0, maxEvents));
      },
      (err) => {
        setError('Stream connection lost');
        setIsConnected(false);
        console.error('Stream error:', err);
      }
    );

    return () => {
      cleanup();
      setIsConnected(false);
    };
  }, [chainIds.join(','), eventTypes.join(','), maxEvents]);

  const getEventIcon = (eventType: string) => {
    switch (eventType) {
      case 'mint': return '✨';
      case 'burn': return '🔥';
      case 'transfer': return '↔️';
      default: return '📋';
    }
  };

  const getEventColor = (eventType: string) => {
    switch (eventType) {
      case 'mint': return 'text-green-600';
      case 'burn': return 'text-red-600';
      case 'transfer': return 'text-blue-600';
      default: return 'text-gray-600';
    }
  };

  return (
    <div className="bg-white rounded-lg shadow">
      {/* Header */}
      <div className="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
        <div>
          <h2 className="text-xl font-semibold text-gray-900">
            Live Blockchain Events
          </h2>
          <p className="text-sm text-gray-500 mt-1">
            Real-time updates across all chains
          </p>
        </div>
        <div className="flex items-center space-x-2">
          <div className={`w-2 h-2 rounded-full ${isConnected ? 'bg-green-500' : 'bg-red-500'}`}></div>
          <span className="text-sm text-gray-600">
            {isConnected ? 'Connected' : 'Disconnected'}
          </span>
        </div>
      </div>

      {/* Events List */}
      <div className="divide-y divide-gray-200 max-h-[600px] overflow-y-auto">
        {error && (
          <div className="px-6 py-4 bg-red-50 text-red-700 border-b border-red-200">
            {error}
          </div>
        )}

        {events.length === 0 ? (
          <div className="px-6 py-12 text-center text-gray-500">
            <div className="text-4xl mb-2">👀</div>
            <div>Waiting for events...</div>
            <div className="text-sm mt-1">
              Listening to {chainIds.length} chain{chainIds.length > 1 ? 's' : ''}
            </div>
          </div>
        ) : (
          events.map((event, index) => {
            const chain = supportedChains.find(c => c.id === event.chain);
            const timeSince = Date.now() - event.timestamp * 1000;
            const timeDisplay = timeSince < 60000 
              ? `${Math.floor(timeSince / 1000)}s ago`
              : `${Math.floor(timeSince / 60000)}m ago`;

            return (
              <div 
                key={`${event.txHash}-${index}`} 
                className="px-6 py-4 hover:bg-gray-50 transition-colors"
              >
                <div className="flex items-start justify-between">
                  <div className="flex items-start space-x-3 flex-1">
                    {/* Event Icon */}
                    <div className="text-2xl">
                      {getEventIcon(event.eventType)}
                    </div>

                    {/* Event Details */}
                    <div className="flex-1 min-w-0">
                      <div className="flex items-center space-x-2">
                        <span className={`font-semibold ${getEventColor(event.eventType)}`}>
                          {event.eventType.toUpperCase()}
                        </span>
                        <span className="text-gray-400">•</span>
                        <span className="text-sm text-gray-600">
                          {chain?.icon} {chain?.name || event.chain}
                        </span>
                        <span className="text-gray-400">•</span>
                        <span className="text-sm text-gray-500">{timeDisplay}</span>
                      </div>

                      <div className="mt-1 text-sm text-gray-600">
                        {event.eventType === 'transfer' ? (
                          <>
                            {formatAddress(event.fromAddress)} → {formatAddress(event.toAddress)}
                          </>
                        ) : event.eventType === 'mint' ? (
                          <>Minted to {formatAddress(event.toAddress)}</>
                        ) : (
                          <>Burned from {formatAddress(event.fromAddress)}</>
                        )}
                      </div>

                      <div className="mt-1 flex items-center space-x-4 text-xs text-gray-500">
                        <span>Amount: {(event.amount / 1e18).toFixed(4)}</span>
                        <span>Block: {event.blockNumber}</span>
                        <a 
                          href={`${chain?.explorer}/tx/${event.txHash}`}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="text-blue-600 hover:text-blue-700"
                        >
                          View Tx →
                        </a>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            );
          })
        )}
      </div>

      {/* Footer Stats */}
      {events.length > 0 && (
        <div className="px-6 py-3 bg-gray-50 border-t border-gray-200">
          <div className="flex justify-between text-sm text-gray-600">
            <span>{events.length} events</span>
            <span>
              {Object.values(events.reduce((acc, e) => ({...acc, [e.chain]: true}), {})).length} active chains
            </span>
          </div>
        </div>
      )}
    </div>
  );
}
