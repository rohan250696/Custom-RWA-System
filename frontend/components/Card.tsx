// Lightweight, reusable card component with responsive design
import { ReactNode } from 'react';

interface CardProps {
  children: ReactNode;
  className?: string;
  hover?: boolean;
  padding?: 'sm' | 'md' | 'lg';
}

export default function Card({ children, className = '', hover = false, padding = 'md' }: CardProps) {
  const paddingClasses = {
    sm: 'p-4',
    md: 'p-6',
    lg: 'p-8',
  };

  return (
    <div
      className={`
        bg-white rounded-lg sm:rounded-xl shadow-md
        ${hover ? 'hover:shadow-xl transition-all transform hover:-translate-y-1' : 'transition-shadow'}
        ${paddingClasses[padding]}
        ${className}
      `}
    >
      {children}
    </div>
  );
}

// Card Header Component
export function CardHeader({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <div className="mb-4 sm:mb-6">
      <h2 className="text-xl sm:text-2xl font-bold text-gray-900">{title}</h2>
      {subtitle && <p className="text-sm sm:text-base text-gray-500 mt-1">{subtitle}</p>}
    </div>
  );
}

// Stat Card for Dashboard
export function StatCard({
  title,
  value,
  icon,
  color = 'blue',
  trend,
}: {
  title: string;
  value: string | number;
  icon?: string;
  color?: 'blue' | 'green' | 'purple' | 'red' | 'yellow';
  trend?: { value: number; positive: boolean };
}) {
  const colorClasses = {
    blue: 'text-blue-600 bg-blue-100',
    green: 'text-green-600 bg-green-100',
    purple: 'text-purple-600 bg-purple-100',
    red: 'text-red-600 bg-red-100',
    yellow: 'text-yellow-600 bg-yellow-100',
  };

  return (
    <Card hover padding="md">
      <div className="flex items-start justify-between">
        <div className="flex-1">
          <div className="text-sm text-gray-500 font-medium mb-1">{title}</div>
          <div className="text-2xl sm:text-3xl font-bold text-gray-900">{value}</div>
          {trend && (
            <div className={`text-xs sm:text-sm mt-2 ${trend.positive ? 'text-green-600' : 'text-red-600'}`}>
              {trend.positive ? '↑' : '↓'} {Math.abs(trend.value)}%
            </div>
          )}
        </div>
        {icon && (
          <div className={`w-10 h-10 sm:w-12 sm:h-12 rounded-lg flex items-center justify-center ${colorClasses[color]}`}>
            <span className="text-xl sm:text-2xl">{icon}</span>
          </div>
        )}
      </div>
    </Card>
  );
}
