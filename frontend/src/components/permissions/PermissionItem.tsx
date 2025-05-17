import React from 'react';
import * as Icon from 'react-feather';
import RiskLevelBadge, { RiskLevel } from './RiskLevelBadge';

export interface Permission {
  id: string;
  name: string;
  description: string;
  riskLevel: RiskLevel;
  category: string;
  isGranted?: boolean;
}

interface PermissionItemProps {
  permission: Permission;
  onToggle?: (id: string, granted: boolean) => void;
  disabled?: boolean;
  showDescription?: boolean;
  showToggle?: boolean;
}

const PermissionItem = ({
  permission,
  onToggle,
  disabled = false,
  showDescription = true,
  showToggle = true
}: PermissionItemProps) => {
  const handleToggle = () => {
    if (onToggle && !disabled) {
      onToggle(permission.id, !permission.isGranted);
    }
  };

  return (
    <div className="bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-4 mb-2 hover:shadow-sm transition-shadow">
      <div className="flex items-start justify-between">
        <div className="flex-1">
          <div className="flex items-center mb-1">
            <h5 className="text-sm font-medium text-gray-900 dark:text-gray-100 mr-2">
              {permission.name}
            </h5>
            <RiskLevelBadge riskLevel={permission.riskLevel} size="sm" />
            <span className="ml-2 px-2 py-0.5 bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400 rounded text-xs">
              {permission.category}
            </span>
          </div>
          
          {showDescription && (
            <p className="text-sm text-gray-600 dark:text-gray-400 mt-1">
              {permission.description}
            </p>
          )}
          
          {permission.riskLevel === 'critical' && (
            <div className="flex items-center mt-2 text-xs text-red-600 dark:text-red-400">
              <Icon.AlertTriangle size={12} className="mr-1" />
              <span>Quyền này có khả năng gây rủi ro bảo mật cao!</span>
            </div>
          )}
        </div>
        
        {showToggle && (
          <div className="ml-4 flex-shrink-0">
            <label className="inline-flex items-center cursor-pointer">
              <input
                type="checkbox"
                className="sr-only peer"
                checked={permission.isGranted}
                onChange={handleToggle}
                disabled={disabled}
              />
              <div className={`
                relative w-11 h-6 bg-gray-200 rounded-full peer 
                dark:bg-gray-700 peer-focus:outline-none peer-focus:ring-4 
                peer-focus:ring-primary-300 dark:peer-focus:ring-primary-800 
                peer-checked:after:translate-x-full peer-checked:after:border-white 
                after:content-[''] after:absolute after:top-[2px] after:left-[2px] 
                after:bg-white after:border-gray-300 after:border after:rounded-full 
                after:h-5 after:w-5 after:transition-all dark:border-gray-600 
                peer-checked:bg-primary-600 ${disabled ? 'opacity-60 cursor-not-allowed' : ''}
              `}></div>
            </label>
          </div>
        )}
      </div>
      
      {permission.riskLevel === 'critical' && permission.isGranted && (
        <div className="mt-3 p-2 bg-red-50 dark:bg-red-900/20 border border-red-100 dark:border-red-900/30 rounded-md">
          <div className="flex text-xs text-red-700 dark:text-red-400">
            <Icon.AlertOctagon size={14} className="mr-2 flex-shrink-0" />
            <p>
              Cảnh báo: Quyền này có thể cho phép người dùng truy cập vào dữ liệu nhạy cảm hoặc thực hiện các hành động nguy hiểm. 
              Chỉ cấp quyền này cho người dùng đáng tin cậy và có yêu cầu công việc cụ thể.
            </p>
          </div>
        </div>
      )}
    </div>
  );
};

export default PermissionItem;