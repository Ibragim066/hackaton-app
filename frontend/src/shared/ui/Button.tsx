import type { ButtonHTMLAttributes, ReactNode } from 'react';

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
  size?: 'sm' | 'md' | 'lg';
  children: ReactNode;
}

const variantStyles: Record<string, string> = {
  primary: 'bg-[#10120f] text-[#b6ff2e] border border-[#10120f] hover:bg-[#242820] focus:ring-[#b6ff2e]',
  secondary: 'bg-white text-[#10120f] border border-[#cfd8c6] hover:border-[#10120f] hover:bg-[#f6faef] focus:ring-[#b6ff2e]',
  danger: 'bg-[#d92d20] text-white border border-[#d92d20] hover:bg-[#b42318] focus:ring-[#f97066]',
  ghost: 'bg-transparent text-[#10120f] border border-transparent hover:bg-[#e9f0e1] focus:ring-[#b6ff2e]',
};

const sizeStyles: Record<string, string> = {
  sm: 'px-3 py-1.5 text-sm',
  md: 'px-4 py-2 text-base',
  lg: 'px-6 py-3 text-lg',
};

export function Button({
  variant = 'primary',
  size = 'md',
  children,
  className = '',
  disabled,
  ...props
}: ButtonProps) {
  return (
    <button
      className={`
        inline-flex items-center justify-center rounded-lg text-center font-semibold
        transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2
        disabled:opacity-50 disabled:cursor-not-allowed
        ${variantStyles[variant]}
        ${sizeStyles[size]}
        ${className}
      `}
      disabled={disabled}
      {...props}
    >
      {children}
    </button>
  );
}
