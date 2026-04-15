import type { SelectHTMLAttributes } from 'react';

interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  label?: string;
  error?: string;
  options: { value: string; label: string }[];
}

export function Select({ label, error, options, className = '', id, ...props }: SelectProps) {
  const selectId = id || label?.toLowerCase().replace(/\s+/g, '-');

  return (
    <div className="flex flex-col gap-1">
      {label && (
        <label htmlFor={selectId} className="text-sm font-semibold text-[#2f362d]">
          {label}
        </label>
      )}
      <select
        id={selectId}
        className={`
          rounded-lg border bg-white px-3 py-2 text-sm text-[#10120f]
          transition-colors
          focus:outline-none focus:ring-2 focus:ring-[#b6ff2e] focus:border-[#10120f]
          ${error ? 'border-red-500' : 'border-[#cfd8c6]'}
          ${className}
        `}
        {...props}
      >
        {options.map((opt) => (
          <option key={opt.value} value={opt.value}>
            {opt.label}
          </option>
        ))}
      </select>
      {error && <span className="text-xs text-red-600">{error}</span>}
    </div>
  );
}
