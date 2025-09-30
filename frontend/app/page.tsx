'use client';

import { useRouter } from 'next/navigation';
import { useAuthStore } from '@/lib/store';
import { useEffect } from 'react';

export default function Home() {
  const router = useRouter();
  const { isAuthenticated } = useAuthStore();

  useEffect(() => {
    if (isAuthenticated) {
      router.push('/dashboard');
    }
  }, [isAuthenticated, router]);

  const chains = [
    { name: 'Ethereum', icon: '⟠', color: 'text-blue-500' },
    { name: 'Polygon', icon: '⬡', color: 'text-purple-500' },
    { name: 'BSC', icon: '💎', color: 'text-yellow-500' },
    { name: 'Arbitrum', icon: '🔷', color: 'text-blue-400' },
    { name: 'Optimism', icon: '🔴', color: 'text-red-500' },
    { name: 'Solana', icon: '◎', color: 'text-green-500' },
  ];

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 via-indigo-50 to-purple-50">
      {/* Hero Section */}
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        {/* Navigation */}
        <nav className="py-6 flex justify-end">
          <div className="flex gap-3 sm:gap-4">
            <button
              onClick={() => router.push('/login')}
              className="px-4 sm:px-6 py-2 text-sm sm:text-base text-gray-700 hover:text-blue-600 font-medium transition-colors"
            >
              Login
            </button>
            <button
              onClick={() => router.push('/register')}
              className="px-4 sm:px-6 py-2 text-sm sm:text-base bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-700 transition-all hover:shadow-lg transform hover:-translate-y-0.5"
            >
              Get Started
            </button>
          </div>
        </nav>

        {/* Hero Content */}
        <div className="flex flex-col items-center justify-center text-center py-12 sm:py-20 lg:py-28">
          {/* Badge */}
          <div className="mb-6 sm:mb-8 inline-flex items-center px-3 sm:px-4 py-1.5 sm:py-2 bg-blue-100 text-blue-700 rounded-full text-xs sm:text-sm font-medium">
            <span className="mr-2">🌐</span>
            Multi-Chain • gRPC • Enterprise-Grade
          </div>

          {/* Main Heading */}
          <h1 className="text-4xl sm:text-5xl md:text-6xl lg:text-7xl font-bold text-gray-900 mb-4 sm:mb-6 leading-tight">
            Tokenize Real-World
            <br />
            <span className="bg-gradient-to-r from-blue-600 to-indigo-600 text-transparent bg-clip-text">
              Assets Globally
            </span>
          </h1>

          {/* Subheading */}
          <p className="text-lg sm:text-xl md:text-2xl text-gray-700 mb-6 sm:mb-8 max-w-3xl px-4">
            Enterprise platform supporting <strong>6+ blockchains</strong> with <strong>real-time gRPC streaming</strong>
          </p>

          {/* CTA Buttons */}
          <div className="flex flex-col sm:flex-row gap-3 sm:gap-4 mb-12 sm:mb-16 w-full sm:w-auto px-4 sm:px-0">
            <button
              onClick={() => router.push('/register')}
              className="px-6 sm:px-8 py-3 sm:py-4 bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-700 transition-all shadow-lg hover:shadow-xl transform hover:-translate-y-1 text-base sm:text-lg"
            >
              Start Tokenizing →
            </button>
            <button
              onClick={() => window.open('https://github.com/rohan250696/Custom-RWA-System', '_blank')}
              className="px-6 sm:px-8 py-3 sm:py-4 bg-white text-gray-700 border-2 border-gray-300 rounded-lg font-semibold hover:border-blue-600 hover:text-blue-600 transition-all text-base sm:text-lg"
            >
              View on GitHub
            </button>
          </div>

          {/* Supported Chains */}
          <div className="mb-8 sm:mb-12">
            <p className="text-sm text-gray-500 mb-4">Supported Blockchains</p>
            <div className="flex flex-wrap justify-center gap-3 sm:gap-4 md:gap-6">
              {chains.map((chain) => (
                <div
                  key={chain.name}
                  className="flex flex-col items-center px-3 sm:px-4 py-2 bg-white rounded-lg shadow-sm hover:shadow-md transition-shadow"
                >
                  <span className={`text-2xl sm:text-3xl ${chain.color} mb-1`}>{chain.icon}</span>
                  <span className="text-xs sm:text-sm text-gray-600">{chain.name}</span>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Features Grid */}
        <div className="pb-16 sm:pb-20 lg:pb-24">
          <h2 className="text-2xl sm:text-3xl font-bold text-center text-gray-900 mb-8 sm:mb-12">
            Why Choose RWA System?
          </h2>
          
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6 lg:gap-8 px-4 sm:px-0">
            {/* Feature 1 */}
            <div className="bg-white p-6 sm:p-8 rounded-xl shadow-md hover:shadow-xl transition-all transform hover:-translate-y-1">
              <div className="w-12 h-12 sm:w-14 sm:h-14 bg-blue-100 rounded-lg flex items-center justify-center mb-4">
                <span className="text-2xl sm:text-3xl">⛓️</span>
              </div>
              <h3 className="text-lg sm:text-xl font-semibold mb-2 text-gray-900">Multi-Chain Native</h3>
              <p className="text-sm sm:text-base text-gray-600 leading-relaxed">
                Deploy to 6+ EVM chains, Solana, and unlimited custom blockchains. Query all chains in parallel.
              </p>
            </div>

            {/* Feature 2 */}
            <div className="bg-white p-6 sm:p-8 rounded-xl shadow-md hover:shadow-xl transition-all transform hover:-translate-y-1">
              <div className="w-12 h-12 sm:w-14 sm:h-14 bg-green-100 rounded-lg flex items-center justify-center mb-4">
                <span className="text-2xl sm:text-3xl">⚡</span>
              </div>
              <h3 className="text-lg sm:text-xl font-semibold mb-2 text-gray-900">Lightning Fast</h3>
              <p className="text-sm sm:text-base text-gray-600 leading-relaxed">
                gRPC architecture delivers 5-10x faster performance. Real-time events with sub-second latency.
              </p>
            </div>

            {/* Feature 3 */}
            <div className="bg-white p-6 sm:p-8 rounded-xl shadow-md hover:shadow-xl transition-all transform hover:-translate-y-1">
              <div className="w-12 h-12 sm:w-14 sm:h-14 bg-purple-100 rounded-lg flex items-center justify-center mb-4">
                <span className="text-2xl sm:text-3xl">🔒</span>
              </div>
              <h3 className="text-lg sm:text-xl font-semibold mb-2 text-gray-900">Enterprise Secure</h3>
              <p className="text-sm sm:text-base text-gray-600 leading-relaxed">
                KYC/AML compliance, role-based access, AWS KMS integration, and comprehensive audit trails.
              </p>
            </div>

            {/* Feature 4 */}
            <div className="bg-white p-6 sm:p-8 rounded-xl shadow-md hover:shadow-xl transition-all transform hover:-translate-y-1">
              <div className="w-12 h-12 sm:w-14 sm:h-14 bg-red-100 rounded-lg flex items-center justify-center mb-4">
                <span className="text-2xl sm:text-3xl">📡</span>
              </div>
              <h3 className="text-lg sm:text-xl font-semibold mb-2 text-gray-900">Real-Time Streaming</h3>
              <p className="text-sm sm:text-base text-gray-600 leading-relaxed">
                Live blockchain events from all chains. Watch mints, burns, and transfers as they happen.
              </p>
            </div>

            {/* Feature 5 */}
            <div className="bg-white p-6 sm:p-8 rounded-xl shadow-md hover:shadow-xl transition-all transform hover:-translate-y-1">
              <div className="w-12 h-12 sm:w-14 sm:h-14 bg-yellow-100 rounded-lg flex items-center justify-center mb-4">
                <span className="text-2xl sm:text-3xl">🌉</span>
              </div>
              <h3 className="text-lg sm:text-xl font-semibold mb-2 text-gray-900">Cross-Chain Bridge</h3>
              <p className="text-sm sm:text-base text-gray-600 leading-relaxed">
                Transfer tokens between chains seamlessly. Built-in lock/unlock mechanism for secure bridging.
              </p>
            </div>

            {/* Feature 6 */}
            <div className="bg-white p-6 sm:p-8 rounded-xl shadow-md hover:shadow-xl transition-all transform hover:-translate-y-1">
              <div className="w-12 h-12 sm:w-14 sm:h-14 bg-indigo-100 rounded-lg flex items-center justify-center mb-4">
                <span className="text-2xl sm:text-3xl">🚀</span>
              </div>
              <h3 className="text-lg sm:text-xl font-semibold mb-2 text-gray-900">Production Ready</h3>
              <p className="text-sm sm:text-base text-gray-600 leading-relaxed">
                Docker/Kubernetes deployment, horizontal scaling, monitoring, and comprehensive documentation.
              </p>
            </div>
          </div>
        </div>

        {/* Stats Section */}
        <div className="bg-white rounded-2xl shadow-xl p-8 sm:p-12 mb-16 sm:mb-20">
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-6 sm:gap-8">
            <div className="text-center">
              <div className="text-3xl sm:text-4xl lg:text-5xl font-bold text-blue-600 mb-2">6+</div>
              <div className="text-sm sm:text-base text-gray-600">Blockchains</div>
            </div>
            <div className="text-center">
              <div className="text-3xl sm:text-4xl lg:text-5xl font-bold text-green-600 mb-2">10x</div>
              <div className="text-sm sm:text-base text-gray-600">Faster (gRPC)</div>
            </div>
            <div className="text-center">
              <div className="text-3xl sm:text-4xl lg:text-5xl font-bold text-purple-600 mb-2">50x</div>
              <div className="text-sm sm:text-base text-gray-600">Event Speed</div>
            </div>
            <div className="text-center">
              <div className="text-3xl sm:text-4xl lg:text-5xl font-bold text-red-600 mb-2">∞</div>
              <div className="text-sm sm:text-base text-gray-600">Custom Chains</div>
            </div>
          </div>
        </div>

        {/* Footer CTA */}
        <div className="text-center pb-12 sm:pb-16">
          <p className="text-sm sm:text-base text-gray-600 mb-4">
            Open Source • MIT License
          </p>
          <a
            href="https://github.com/rohan250696/Custom-RWA-System"
            target="_blank"
            rel="noopener noreferrer"
            className="text-blue-600 hover:text-blue-700 font-medium text-sm sm:text-base"
          >
            View on GitHub →
          </a>
        </div>
      </div>
    </div>
  );
}
