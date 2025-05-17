import React, { useState, useMemo } from 'react';
import * as Icon from 'react-feather';
import PermissionItem, { Permission } from './PermissionItem';
import RiskLevelBadge, { RiskLevel } from './RiskLevelBadge';

interface PermissionListProps {
  permissions: Permission[];
  onTogglePermission?: (id: string, granted: boolean) => void;
  loading?: boolean;
  disabled?: boolean;
  showFilters?: boolean;
}

const PermissionList = ({
  permissions,
  onTogglePermission,
  loading = false,
  disabled = false,
  showFilters = true
}: PermissionListProps) => {
  const [search, setSearch] = useState('');
  const [selectedRiskLevel, setSelectedRiskLevel] = useState<RiskLevel | 'all'>('all');
  const [selectedCategory, setSelectedCategory] = useState<string>('all');

  // Trích xuất các danh mục duy nhất từ danh sách quyền
  const categories = useMemo(() => {
    const uniqueCategories = Array.from(new Set(permissions.map(p => p.category)));
    return ['all', ...uniqueCategories];
  }, [permissions]);

  // Lọc danh sách quyền truy cập
  const filteredPermissions = useMemo(() => {
    return permissions.filter(permission => {
      // Lọc theo từ khóa tìm kiếm
      const matchesSearch = 
        search === '' || 
        permission.name.toLowerCase().includes(search.toLowerCase()) ||
        permission.description.toLowerCase().includes(search.toLowerCase());
      
      // Lọc theo mức độ rủi ro
      const matchesRiskLevel = selectedRiskLevel === 'all' || permission.riskLevel === selectedRiskLevel;
      
      // Lọc theo danh mục
      const matchesCategory = selectedCategory === 'all' || permission.category === selectedCategory;
      
      return matchesSearch && matchesRiskLevel && matchesCategory;
    });
  }, [permissions, search, selectedRiskLevel, selectedCategory]);

  // Nhóm quyền theo mức độ rủi ro nếu không có bộ lọc nào được áp dụng
  const permissionsByRiskLevel = useMemo(() => {
    if (search || selectedRiskLevel !== 'all' || selectedCategory !== 'all') {
      // Nếu có bộ lọc, không nhóm mà hiển thị tất cả
      return {
        filtered: filteredPermissions
      };
    }

    // Nhóm quyền theo mức độ rủi ro
    return {
      critical: filteredPermissions.filter(p => p.riskLevel === 'critical'),
      high: filteredPermissions.filter(p => p.riskLevel === 'high'),
      medium: filteredPermissions.filter(p => p.riskLevel === 'medium'),
      low: filteredPermissions.filter(p => p.riskLevel === 'low'),
      safe: filteredPermissions.filter(p => p.riskLevel === 'safe')
    };
  }, [filteredPermissions, search, selectedRiskLevel, selectedCategory]);

  if (loading) {
    return (
      <div className="flex justify-center items-center py-8">
        <Icon.Loader className="animate-spin text-primary-500" size={32} />
        <span className="ml-2 text-gray-600 dark:text-gray-400">Đang tải...</span>
      </div>
    );
  }

  if (permissions.length === 0) {
    return (
      <div className="bg-gray-50 dark:bg-gray-800 rounded-md p-6 text-center">
        <Icon.Shield className="mx-auto text-gray-400" size={32} />
        <h3 className="mt-2 text-sm font-medium text-gray-900 dark:text-gray-100">Không có quyền</h3>
        <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Không tìm thấy quyền truy cập nào trong danh sách.
        </p>
      </div>
    );
  }

  return (
    <div>
      {/* Bộ lọc và tìm kiếm */}
      {showFilters && (
        <div className="mb-4 p-4 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700">
          <div className="flex flex-col md:flex-row gap-4">
            <div className="flex-1">
              <label htmlFor="search-permissions" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Tìm kiếm
              </label>
              <div className="relative">
                <input
                  type="text"
                  id="search-permissions"
                  className="block w-full pl-10 pr-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 dark:bg-gray-700 dark:text-white sm:text-sm"
                  placeholder="Tìm kiếm quyền..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                />
                <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <Icon.Search className="h-4 w-4 text-gray-400" />
                </div>
              </div>
            </div>
            
            <div>
              <label htmlFor="risk-level-filter" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Mức độ rủi ro
              </label>
              <select
                id="risk-level-filter"
                className="block w-full pl-3 pr-10 py-2 text-base border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm rounded-md dark:bg-gray-700 dark:text-white"
                value={selectedRiskLevel}
                onChange={(e) => setSelectedRiskLevel(e.target.value as RiskLevel | 'all')}
              >
                <option value="all">Tất cả các mức độ</option>
                <option value="critical">Cực kỳ nguy hiểm</option>
                <option value="high">Nguy hiểm cao</option>
                <option value="medium">Cần chú ý</option>
                <option value="low">Thấp</option>
                <option value="safe">An toàn</option>
              </select>
            </div>
            
            <div>
              <label htmlFor="category-filter" className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                Danh mục
              </label>
              <select
                id="category-filter"
                className="block w-full pl-3 pr-10 py-2 text-base border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm rounded-md dark:bg-gray-700 dark:text-white"
                value={selectedCategory}
                onChange={(e) => setSelectedCategory(e.target.value)}
              >
                <option value="all">Tất cả danh mục</option>
                {categories.filter(cat => cat !== 'all').map(category => (
                  <option key={category} value={category}>{category}</option>
                ))}
              </select>
            </div>
          </div>
          
          {/* Hiển thị số lượng quyền sau khi lọc */}
          <div className="mt-4 text-sm text-gray-500 dark:text-gray-400">
            Tìm thấy <span className="font-medium text-gray-700 dark:text-gray-300">{filteredPermissions.length}</span> quyền truy cập
            {(search || selectedRiskLevel !== 'all' || selectedCategory !== 'all') && (
              <button 
                className="ml-2 text-primary-600 hover:text-primary-500 dark:text-primary-400 dark:hover:text-primary-300"
                onClick={() => {
                  setSearch('');
                  setSelectedRiskLevel('all');
                  setSelectedCategory('all');
                }}
              >
                <Icon.X size={14} className="inline mr-1" />
                Xóa bộ lọc
              </button>
            )}
          </div>
        </div>
      )}
      
      {/* Danh sách quyền */}
      <div className="space-y-6">
        {/* Hiển thị có nhóm theo mức độ rủi ro khi không có bộ lọc nào được áp dụng */}
        {!search && selectedRiskLevel === 'all' && selectedCategory === 'all' ? (
          <>
            {permissionsByRiskLevel.critical && permissionsByRiskLevel.critical.length > 0 && (
              <div>
                <div className="flex items-center mb-2">
                  <h3 className="text-lg font-medium text-gray-900 dark:text-gray-100 mr-2">Quyền cực kỳ nguy hiểm</h3>
                  <RiskLevelBadge riskLevel="critical" />
                </div>
                <div className="space-y-2">
                  {permissionsByRiskLevel.critical.map(permission => (
                    <PermissionItem
                      key={permission.id}
                      permission={permission}
                      onToggle={onTogglePermission}
                      disabled={disabled}
                    />
                  ))}
                </div>
              </div>
            )}
            
            {permissionsByRiskLevel.high && permissionsByRiskLevel.high.length > 0 && (
              <div>
                <div className="flex items-center mb-2">
                  <h3 className="text-lg font-medium text-gray-900 dark:text-gray-100 mr-2">Quyền nguy hiểm cao</h3>
                  <RiskLevelBadge riskLevel="high" />
                </div>
                <div className="space-y-2">
                  {permissionsByRiskLevel.high.map(permission => (
                    <PermissionItem
                      key={permission.id}
                      permission={permission}
                      onToggle={onTogglePermission}
                      disabled={disabled}
                    />
                  ))}
                </div>
              </div>
            )}
            
            {permissionsByRiskLevel.medium && permissionsByRiskLevel.medium.length > 0 && (
              <div>
                <div className="flex items-center mb-2">
                  <h3 className="text-lg font-medium text-gray-900 dark:text-gray-100 mr-2">Quyền cần chú ý</h3>
                  <RiskLevelBadge riskLevel="medium" />
                </div>
                <div className="space-y-2">
                  {permissionsByRiskLevel.medium.map(permission => (
                    <PermissionItem
                      key={permission.id}
                      permission={permission}
                      onToggle={onTogglePermission}
                      disabled={disabled}
                    />
                  ))}
                </div>
              </div>
            )}
            
            {permissionsByRiskLevel.low && permissionsByRiskLevel.low.length > 0 && (
              <div>
                <div className="flex items-center mb-2">
                  <h3 className="text-lg font-medium text-gray-900 dark:text-gray-100 mr-2">Quyền rủi ro thấp</h3>
                  <RiskLevelBadge riskLevel="low" />
                </div>
                <div className="space-y-2">
                  {permissionsByRiskLevel.low.map(permission => (
                    <PermissionItem
                      key={permission.id}
                      permission={permission}
                      onToggle={onTogglePermission}
                      disabled={disabled}
                    />
                  ))}
                </div>
              </div>
            )}
            
            {permissionsByRiskLevel.safe && permissionsByRiskLevel.safe.length > 0 && (
              <div>
                <div className="flex items-center mb-2">
                  <h3 className="text-lg font-medium text-gray-900 dark:text-gray-100 mr-2">Quyền an toàn</h3>
                  <RiskLevelBadge riskLevel="safe" />
                </div>
                <div className="space-y-2">
                  {permissionsByRiskLevel.safe.map(permission => (
                    <PermissionItem
                      key={permission.id}
                      permission={permission}
                      onToggle={onTogglePermission}
                      disabled={disabled}
                    />
                  ))}
                </div>
              </div>
            )}
          </>
        ) : (
          // Hiển thị danh sách đã lọc khi có bộ lọc được áp dụng
          <div className="space-y-2">
            {filteredPermissions.length > 0 ? (
              filteredPermissions.map(permission => (
                <PermissionItem
                  key={permission.id}
                  permission={permission}
                  onToggle={onTogglePermission}
                  disabled={disabled}
                />
              ))
            ) : (
              <div className="bg-gray-50 dark:bg-gray-800 rounded-md p-6 text-center">
                <Icon.Search className="mx-auto text-gray-400" size={32} />
                <h3 className="mt-2 text-sm font-medium text-gray-900 dark:text-gray-100">Không tìm thấy kết quả</h3>
                <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                  Không tìm thấy quyền truy cập nào phù hợp với bộ lọc đã chọn.
                </p>
                <button 
                  className="mt-3 inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                  onClick={() => {
                    setSearch('');
                    setSelectedRiskLevel('all');
                    setSelectedCategory('all');
                  }}
                >
                  <Icon.RefreshCw size={16} className="mr-2" />
                  Đặt lại bộ lọc
                </button>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
};

export default PermissionList;