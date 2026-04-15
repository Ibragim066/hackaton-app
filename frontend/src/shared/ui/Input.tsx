import type { InputHTMLAttributes } from 'react';

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
}

export function Input({ label, error, className = '', id, ...props }: InputProps) {
  const inputId = id || label?.toLowerCase().replace(/\s+/g, '-');

  return (
    <div className="flex flex-col gap-1">
      {label && (
        <label htmlFor={inputId} className="text-sm font-semibold text-[#2f362d]">
          {label}
        </label>
      )}
      <input
        id={inputId}
        className={`
          rounded-lg border bg-white px-3 py-2 text-sm text-[#10120f]
          transition-colors
          placeholder:text-[#7b8577]
          focus:outline-none focus:ring-2 focus:ring-[#b6ff2e] focus:border-[#10120f]
          ${error ? 'border-red-500' : 'border-[#cfd8c6]'}
          ${className}
        `}
        {...props}
      />
      {error && <span className="text-xs text-red-600">{error}</span>}
    </div>
  );
}
