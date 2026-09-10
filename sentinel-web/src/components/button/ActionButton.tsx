/**
 * @file ActionButton.tsx
 * @description 通用戰情操作按鈕組件 / General War Room Action Button Component
 * @description_en Configurable industrial style button with variant states and active highlights
 * @description_zh 具備深曜石安防工業外觀、狀態切換與發光回饋之通用操作按鈕
 */

import React from 'react';

// ========================================
// 組件屬性型別定義 / Component Props Types
// ========================================

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'warning' | 'ghost';

export interface ActionButtonProps {
  label: string;
  icon?: React.ReactNode;
  active?: boolean;
  disabled?: boolean;
  variant?: ButtonVariant;
  size?: 'sm' | 'md' | 'lg';
  onClick?: () => void;
  className?: string;
  title?: string;
}

// ========================================
// 主組件實作 / Main Component Implementation
// ========================================

export const ActionButton: React.FC<ActionButtonProps> = ({
  label,
  icon,
  active = false,
  disabled = false,
  variant = 'secondary',
  size = 'md',
  onClick,
  className = '',
  title,
}) => {
  // 樣式變體映射
  const variantClasses: Record<ButtonVariant, string> = {
    primary: active
      ? 'bg-teal-600 border-teal-400 text-white shadow-lg shadow-teal-900/40'
      : 'bg-teal-700/80 hover:bg-teal-600 border-teal-500/50 text-slate-100',
    secondary: active
      ? 'bg-slate-700 border-teal-500 text-teal-300 shadow-md shadow-teal-950/50'
      : 'bg-slate-800/90 hover:bg-slate-700/90 border-slate-700 text-slate-300',
    danger: active
      ? 'bg-red-600 border-red-400 text-white shadow-lg shadow-red-900/50'
      : 'bg-red-950/70 hover:bg-red-800/80 border-red-700/60 text-red-200',
    warning: active
      ? 'bg-amber-600 border-amber-400 text-white shadow-lg shadow-amber-900/50'
      : 'bg-amber-950/70 hover:bg-amber-800/80 border-amber-700/60 text-amber-200',
    ghost: active
      ? 'bg-slate-800 text-teal-400 border-slate-600'
      : 'hover:bg-slate-800/60 text-slate-400 hover:text-slate-200 border-transparent',
  };

  const sizeClasses: Record<'sm' | 'md' | 'lg', string> = {
    sm: 'px-2.5 py-1 text-xs gap-1.5',
    md: 'px-3 py-1.5 text-sm gap-2',
    lg: 'px-4 py-2 text-base gap-2.5',
  };

  return (
    <button
      type="button"
      title={title || label}
      disabled={disabled}
      onClick={onClick}
      className={`
        inline-flex items-center justify-center font-medium rounded-md border
        transition-all duration-150 select-none outline-none
        ${variantClasses[variant]}
        ${sizeClasses[size]}
        ${disabled ? 'opacity-40 cursor-not-allowed' : 'cursor-pointer active:scale-95'}
        ${className}
      `}
    >
      {icon && <span className="flex-shrink-0">{icon}</span>}
      <span className="truncate">{label}</span>
    </button>
  );
};
