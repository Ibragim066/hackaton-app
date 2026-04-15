import type { ReactNode } from 'react';

interface BadgeProps {
  children: ReactNode;
  variant?: 'default' | 'primary' | 'success' | 'warning';
  className?: string;
}

const variantStyles: Record<string, string> = {
  default: 'bg-[#eef3e8] text-[#3f493b] border border-[#dce3d5]',
  primary: 'bg-[#10120f] text-[#b6ff2e] border border-[#10120f]',
  success: 'bg-[#e6ffd0] text-[#245900] border border-[#b6ff2e]',
  warning: 'bg-[#fff4cc] text-[#6a4a00] border border-[#f2c94c]',
};

export function Badge({ children, variant = 'default', className = '' }: BadgeProps) {
  return (
    <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${variantStyles[variant]} ${className}`}>
      {children}
    </span>
  );
}
