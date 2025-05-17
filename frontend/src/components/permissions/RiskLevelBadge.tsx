import React from 'react';
import * as Icon from 'react-feather';

export type RiskLevel = 'critical' | 'high' | 'medium' | 'low' | 'safe';

interface RiskLevelBadgeProps {
  riskLevel: RiskLevel;
  showIcon?: boolean;
  showText?: boolean;
  size?: 'sm' | 'md' | 'lg';
}

interface RiskLevelConfig {
  color: string;
  bgColor: string;
  darkBgColor: string;
  icon: React.ReactNode;
  label: string;
}

/**
 * Component hiển thị nhãn mức độ rủi ro cho quyền truy cập
 */
const RiskLevelBadge = ({ 
  riskLevel, 
  showIcon = true, 
  showText = true,
  size = 'md' 
}: RiskLevelBadgeProps) => {
  // Cấu hình màu sắc và biểu tượng cho từng mức độ rủi ro
  const riskLevelConfig: Record<RiskLevel, RiskLevelConfig> = {
    critical: {
      color: 'text-red-700 dark:text-red-300',
      bgColor: 'bg-red-100',
      darkBgColor: 'dark:bg-red-900',
      icon: <Icon.AlertTriangle size={size === 'sm' ? 12 : size === 'lg' ? 18 : 14} />,
      label: 'Cực kỳ nguy hiểm'
    },
    high: {
      color: 'text-orange-700 dark:text-orange-300',
      bgColor: 'bg-orange-100',
      darkBgColor: 'dark:bg-orange-900',
      icon: <Icon.AlertCircle size={size === 'sm' ? 12 : size === 'lg' ? 18 : 14} />,
      label: 'Nguy hiểm cao'
    },
    medium: {
      color: 'text-yellow-700 dark:text-yellow-300',
      bgColor: 'bg-yellow-100',
      darkBgColor: 'dark:bg-yellow-900',
      icon: <Icon.AlertCircle size={size === 'sm' ? 12 : size === 'lg' ? 18 : 14} />,
      label: 'Cần chú ý'
    },
    low: {
      color: 'text-blue-700 dark:text-blue-300',
      bgColor: 'bg-blue-100',
      darkBgColor: 'dark:bg-blue-900',
      icon: <Icon.Info size={size === 'sm' ? 12 : size === 'lg' ? 18 : 14} />,
      label: 'Thấp'
    },
    safe: {
      color: 'text-green-700 dark:text-green-300',
      bgColor: 'bg-green-100', 
      darkBgColor: 'dark:bg-green-900',
      icon: <Icon.Check size={size === 'sm' ? 12 : size === 'lg' ? 18 : 14} />,
      label: 'An toàn'
    }
  };

  const config = riskLevelConfig[riskLevel];
  
  // Cấu hình style dựa trên size
  const sizeClasses = {
    sm: 'text-xs px-1.5 py-0.5',
    md: 'text-sm px-2.5 py-1',
    lg: 'text-base px-3 py-1.5'
  };

  return (
    <span 
      className={`inline-flex items-center justify-center rounded-full ${config.bgColor} ${config.darkBgColor} ${config.color} font-medium ${sizeClasses[size]}`}
    >
      {showIcon && <span className="mr-1">{config.icon}</span>}
      {showText && config.label}
    </span>
  );
};

export default RiskLevelBadge;