import type { ReactNode } from 'react';

interface CardProps {
  children: ReactNode;
  className?: string;
  onClick?: () => void;
}

export function Card({ children, className = '', onClick }: CardProps) {
  return (
    <div
      className={`field-surface rounded-lg p-4 ${onClick ? 'cursor-pointer hover:border-[#10120f] hover:shadow-[0_10px_30px_rgba(16,18,15,0.10)] transition-all' : ''} ${className}`}
      onClick={onClick}
    >
      {children}
    </div>
  );
}
