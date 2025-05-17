import React, { useState, useEffect } from 'react';
import * as Icon from 'react-feather';
import PermissionList from '../../components/permissions/PermissionList';
import RiskLevelBadge, { RiskLevel } from '../../components/permissions/RiskLevelBadge';
import { Permission } from '../../components/permissions/PermissionItem';

// Mock data cho quyền truy cập (sẽ được thay thế bằng gọi API thực tế)
const MOCK_PERMISSIONS: Permission[] = [
  // Quyền cực kỳ nguy hiểm
  {
    id: 'delete_all_users',
    name: 'Xóa tất cả người dùng',
    description: 'Cho phép xóa tất cả người dùng trong hệ thống, bao gồm cả quản trị viên.',
    riskLevel: 'critical',
    category: 'Quản lý người dùng',
    isGranted: false
  },
  {
    id: 'modify_system_config',
    name: 'Sửa đổi cấu hình hệ thống',
    description: 'Cho phép thay đổi các cài đặt quan trọng của hệ thống, có thể ảnh hưởng đến tính khả dụng.',
    riskLevel: 'critical',
    category: 'Cấu hình hệ thống',
    isGranted: false
  },
  {
    id: 'full_database_access',
    name: 'Truy cập toàn quyền vào cơ sở dữ liệu',
    description: 'Cho phép thực hiện các truy vấn trực tiếp đến cơ sở dữ liệu và thay đổi dữ liệu.',
    riskLevel: 'critical',
    category: 'Cơ sở dữ liệu',
    isGranted: false
  },
  
  // Quyền nguy hiểm cao
  {
    id: 'modify_user_roles',
    name: 'Sửa đổi vai trò người dùng',
    description: 'Cho phép thay đổi vai trò của người dùng, có thể dẫn đến việc cấp quyền không phù hợp.',
    riskLevel: 'high',
    category: 'Quản lý người dùng',
    isGranted: true
  },
  {
    id: 'create_api_keys',
    name: 'Tạo API keys',
    description: 'Cho phép tạo API keys với các quyền tương đương với người dùng tạo ra chúng.',
    riskLevel: 'high',
    category: 'API & Tích hợp',
    isGranted: true
  },
  {
    id: 'modify_oauth_settings',
    name: 'Sửa đổi cài đặt OAuth',
    description: 'Cho phép thay đổi cài đặt OAuth, có thể ảnh hưởng đến quy trình đăng nhập.',
    riskLevel: 'high',
    category: 'Xác thực & Ủy quyền',
    isGranted: false
  },
  
  // Quyền cần chú ý
  {
    id: 'view_audit_logs',
    name: 'Xem nhật ký kiểm toán',
    description: 'Cho phép xem các hoạt động của người dùng trong hệ thống, bao gồm dữ liệu nhạy cảm.',
    riskLevel: 'medium',
    category: 'Kiểm toán & Tuân thủ',
    isGranted: true
  },
  {
    id: 'reset_user_passwords',
    name: 'Đặt lại mật khẩu người dùng',
    description: 'Cho phép đặt lại mật khẩu của người dùng khác mà không cần xác minh danh tính.',
    riskLevel: 'medium',
    category: 'Quản lý người dùng',
    isGranted: false
  },
  {
    id: 'modify_mfa_settings',
    name: 'Sửa đổi cài đặt MFA',
    description: 'Cho phép thay đổi cài đặt xác thực đa yếu tố cho người dùng.',
    riskLevel: 'medium',
    category: 'Xác thực & Ủy quyền',
    isGranted: true
  },
  
  // Quyền rủi ro thấp
  {
    id: 'create_users',
    name: 'Tạo người dùng',
    description: 'Cho phép tạo người dùng mới trong hệ thống.',
    riskLevel: 'low',
    category: 'Quản lý người dùng',
    isGranted: true
  },
  {
    id: 'view_system_health',
    name: 'Xem tình trạng hệ thống',
    description: 'Cho phép xem các chỉ số sức khỏe hệ thống, thông tin hiệu suất và trạng thái dịch vụ.',
    riskLevel: 'low',
    category: 'Giám sát',
    isGranted: true
  },
  {
    id: 'manage_announcements',
    name: 'Quản lý thông báo',
    description: 'Cho phép tạo, chỉnh sửa và xóa các thông báo hệ thống hiển thị cho người dùng.',
    riskLevel: 'low',
    category: 'Nội dung',
    isGranted: false
  },
  
  // Quyền an toàn
  {
    id: 'view_own_profile',
    name: 'Xem hồ sơ cá nhân',
    description: 'Cho phép người dùng xem thông tin hồ sơ cá nhân của mình.',
    riskLevel: 'safe',
    category: 'Hồ sơ người dùng',
    isGranted: true
  },
  {
    id: 'change_own_password',
    name: 'Thay đổi mật khẩu cá nhân',
    description: 'Cho phép người dùng thay đổi mật khẩu của tài khoản mình.',
    riskLevel: 'safe',
    category: 'Hồ sơ người dùng',
    isGranted: true
  },
  {
    id: 'view_documentation',
    name: 'Xem tài liệu',
    description: 'Cho phép truy cập vào tài liệu hệ thống và hướng dẫn sử dụng.',
    riskLevel: 'safe',
    category: 'Tài liệu',
    isGranted: true
  }
];

const PermissionsPage = () => {
  const [permissions, setPermissions] = useState<Permission[]>([]);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState<'all' | 'role'>('all');
  const [selectedRole, setSelectedRole] = useState<string | null>(null);
  const [showRiskLevelInfo, setShowRiskLevelInfo] = useState(false);

  // Lấy danh sách quyền
  useEffect(() => {
    // Giả lập API call
    setTimeout(() => {
      setPermissions(MOCK_PERMISSIONS);
      setLoading(false);
    }, 1000);
  }, []);

  // Xử lý thay đổi trạng thái quyền
  const handleTogglePermission = (id: string, granted: boolean) => {
    setPermissions(prevPermissions => 
      prevPermissions.map(permission => 
        permission.id === id ? { ...permission, isGranted: granted } : permission
      )
    );
  };

  // Thống kê quyền theo mức độ rủi ro
  const permissionStats = {
    total: permissions.length,
    granted: permissions.filter(p => p.isGranted).length,
    critical: permissions.filter(p => p.riskLevel === 'critical' && p.isGranted).length,
    high: permissions.filter(p => p.riskLevel === 'high' && p.isGranted).length,
    medium: permissions.filter(p => p.riskLevel === 'medium' && p.isGranted).length,
    low: permissions.filter(p => p.riskLevel === 'low' && p.isGranted).length,
    safe: permissions.filter(p => p.riskLevel === 'safe' && p.isGranted).length
  };

  // Điểm rủi ro tổng thể dựa trên số lượng quyền nguy hiểm đã cấp
  const calculateRiskScore = () => {
    const weights = {
      critical: 100,
      high: 50,
      medium: 20,
      low: 5,
      safe: 0
    };
    
    const score = 
      permissionStats.critical * weights.critical + 
      permissionStats.high * weights.high +
      permissionStats.medium * weights.medium +
      permissionStats.low * weights.low;
    
    // Đánh giá mức độ rủi ro
    if (permissionStats.critical > 0) return 'critical';
    if (score >= 100) return 'high';
    if (score >= 50) return 'medium';
    if (score >= 20) return 'low';
    return 'safe';
  };

  const riskScore = calculateRiskScore();

  return (
    <div className="container mx-auto p-6">
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-gray-900 dark:text-white mb-2">Quản lý quyền truy cập</h1>
        <p className="text-gray-600 dark:text-gray-400">
          Quản lý và phân cấp quyền truy cập trong hệ thống dựa trên mức độ rủi ro.
        </p>
      </div>
      
      {/* Card thống kê tổng quan */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6">
        <div className="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
          <div className="flex justify-between items-start mb-4">
            <h2 className="text-lg font-semibold text-gray-900 dark:text-white">Tổng quan rủi ro</h2>
            <button 
              className="text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200"
              onClick={() => setShowRiskLevelInfo(!showRiskLevelInfo)}
            >
              <Icon.Info size={18} />
            </button>
          </div>
          
          {showRiskLevelInfo && (
            <div className="bg-gray-50 dark:bg-gray-700 p-4 rounded-md mb-4 text-sm">
              <h3 className="font-medium text-gray-900 dark:text-white mb-2">Mức độ rủi ro của quyền truy cập</h3>
              <ul className="space-y-2">
                <li className="flex items-center">
                  <RiskLevelBadge riskLevel="critical" size="sm" />
                  <span className="ml-2 text-gray-700 dark:text-gray-300">Có thể gây hại nghiêm trọng đến hệ thống hoặc dữ liệu</span>
                </li>
                <li className="flex items-center">
                  <RiskLevelBadge riskLevel="high" size="sm" />
                  <span className="ml-2 text-gray-700 dark:text-gray-300">Có khả năng gây rủi ro đáng kể về bảo mật</span>
                </li>
                <li className="flex items-center">
                  <RiskLevelBadge riskLevel="medium" size="sm" />
                  <span className="ml-2 text-gray-700 dark:text-gray-300">Cần giám sát và đánh giá kỹ lưỡng</span>
                </li>
                <li className="flex items-center">
                  <RiskLevelBadge riskLevel="low" size="sm" />
                  <span className="ml-2 text-gray-700 dark:text-gray-300">Rủi ro thấp, thông thường an toàn</span>
                </li>
                <li className="flex items-center">
                  <RiskLevelBadge riskLevel="safe" size="sm" />
                  <span className="ml-2 text-gray-700 dark:text-gray-300">Không có rủi ro đáng kể</span>
                </li>
              </ul>
              <button 
                className="text-primary-600 hover:text-primary-700 dark:text-primary-400 dark:hover:text-primary-300 mt-2 text-xs font-medium"
                onClick={() => setShowRiskLevelInfo(false)}
              >
                Đóng
              </button>
            </div>
          )}
          
          <div className="flex items-center mb-6">
            <div className="w-16 h-16 rounded-full flex items-center justify-center mr-4 border-4" 
              style={{ 
                borderColor: 
                  riskScore === 'critical' ? '#ef4444' : 
                  riskScore === 'high' ? '#f97316' : 
                  riskScore === 'medium' ? '#eab308' : 
                  riskScore === 'low' ? '#3b82f6' : 
                  '#22c55e'
              }}
            >
              <span className="text-2xl font-bold" style={{ 
                color: 
                  riskScore === 'critical' ? '#ef4444' : 
                  riskScore === 'high' ? '#f97316' : 
                  riskScore === 'medium' ? '#eab308' : 
                  riskScore === 'low' ? '#3b82f6' : 
                  '#22c55e'
              }}>
                {permissionStats.granted}
              </span>
            </div>
            <div>
              <p className="text-sm text-gray-500 dark:text-gray-400">Đã cấp {permissionStats.granted} / {permissionStats.total} quyền</p>
              <div className="flex items-center mt-1">
                <span className="text-sm font-medium mr-2">Mức độ rủi ro:</span>
                <RiskLevelBadge riskLevel={riskScore as RiskLevel} />
              </div>
            </div>
          </div>
          
          <div className="space-y-3">
            <div className="flex justify-between items-center text-sm">
              <div className="flex items-center">
                <RiskLevelBadge riskLevel="critical" size="sm" showText={false} />
                <span className="ml-1 text-gray-700 dark:text-gray-300">Cực kỳ nguy hiểm</span>
              </div>
              <span className="font-medium">{permissionStats.critical} quyền</span>
            </div>
            <div className="flex justify-between items-center text-sm">
              <div className="flex items-center">
                <RiskLevelBadge riskLevel="high" size="sm" showText={false} />
                <span className="ml-1 text-gray-700 dark:text-gray-300">Nguy hiểm cao</span>
              </div>
              <span className="font-medium">{permissionStats.high} quyền</span>
            </div>
            <div className="flex justify-between items-center text-sm">
              <div className="flex items-center">
                <RiskLevelBadge riskLevel="medium" size="sm" showText={false} />
                <span className="ml-1 text-gray-700 dark:text-gray-300">Cần chú ý</span>
              </div>
              <span className="font-medium">{permissionStats.medium} quyền</span>
            </div>
            <div className="flex justify-between items-center text-sm">
              <div className="flex items-center">
                <RiskLevelBadge riskLevel="low" size="sm" showText={false} />
                <span className="ml-1 text-gray-700 dark:text-gray-300">Thấp</span>
              </div>
              <span className="font-medium">{permissionStats.low} quyền</span>
            </div>
            <div className="flex justify-between items-center text-sm">
              <div className="flex items-center">
                <RiskLevelBadge riskLevel="safe" size="sm" showText={false} />
                <span className="ml-1 text-gray-700 dark:text-gray-300">An toàn</span>
              </div>
              <span className="font-medium">{permissionStats.safe} quyền</span>
            </div>
          </div>
        </div>
        
        <div className="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">Các quyền rủi ro cao đã cấp</h2>
          
          {loading ? (
            <div className="flex justify-center items-center py-8">
              <Icon.Loader className="animate-spin text-primary-500" size={32} />
            </div>
          ) : (
            <>
              {permissions.filter(p => (p.riskLevel === 'critical' || p.riskLevel === 'high') && p.isGranted).length > 0 ? (
                <div className="space-y-3">
                  {permissions
                    .filter(p => p.riskLevel === 'critical' && p.isGranted)
                    .map(permission => (
                      <div key={permission.id} className="p-3 bg-red-50 dark:bg-red-900/20 rounded-md border border-red-100 dark:border-red-900/30">
                        <div className="flex items-center">
                          <RiskLevelBadge riskLevel="critical" size="sm" showText={false} />
                          <span className="ml-2 font-medium text-gray-900 dark:text-white">{permission.name}</span>
                        </div>
                        <p className="mt-1 text-xs text-gray-600 dark:text-gray-400">{permission.description}</p>
                      </div>
                    ))
                  }
                  
                  {permissions
                    .filter(p => p.riskLevel === 'high' && p.isGranted)
                    .map(permission => (
                      <div key={permission.id} className="p-3 bg-orange-50 dark:bg-orange-900/20 rounded-md border border-orange-100 dark:border-orange-900/30">
                        <div className="flex items-center">
                          <RiskLevelBadge riskLevel="high" size="sm" showText={false} />
                          <span className="ml-2 font-medium text-gray-900 dark:text-white">{permission.name}</span>
                        </div>
                        <p className="mt-1 text-xs text-gray-600 dark:text-gray-400">{permission.description}</p>
                      </div>
                    ))
                  }
                </div>
              ) : (
                <div className="text-center py-8">
                  <Icon.Shield className="mx-auto text-green-500" size={32} />
                  <h3 className="mt-2 text-sm font-medium text-gray-900 dark:text-white">Không có quyền rủi ro cao đã cấp</h3>
                  <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                    Hệ thống của bạn không có quyền nguy hiểm nào đang được cấp.
                  </p>
                </div>
              )}
            </>
          )}
        </div>
      </div>
      
      {/* Tabs để chọn chế độ xem */}
      <div className="border-b border-gray-200 dark:border-gray-700 mb-6">
        <nav className="-mb-px flex space-x-8">
          <button
            className={`pb-4 font-medium text-sm border-b-2 ${
              activeTab === 'all'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 dark:text-gray-400 dark:hover:text-gray-300'
            }`}
            onClick={() => setActiveTab('all')}
          >
            Tất cả quyền
          </button>
          <button
            className={`pb-4 font-medium text-sm border-b-2 ${
              activeTab === 'role'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 dark:text-gray-400 dark:hover:text-gray-300'
            }`}
            onClick={() => setActiveTab('role')}
          >
            Quản lý quyền theo vai trò
          </button>
        </nav>
      </div>
      
      {/* Nội dung dựa trên tab đang chọn */}
      {activeTab === 'all' ? (
        <div className="bg-white dark:bg-gray-800 rounded-lg shadow">
          <div className="p-6">
            <h2 className="text-lg font-semibold text-gray-900 dark:text-white mb-4">Danh sách quyền hệ thống</h2>
            <PermissionList
              permissions={permissions}
              onTogglePermission={handleTogglePermission}
              loading={loading}
            />
          </div>
        </div>
      ) : (
        <div className="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
          <div className="flex justify-between items-center mb-6">
            <h2 className="text-lg font-semibold text-gray-900 dark:text-white">Quyền theo vai trò</h2>
            <select
              className="block w-64 pl-3 pr-10 py-2 text-base border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm rounded-md dark:bg-gray-700 dark:text-white"
              value={selectedRole || ''}
              onChange={(e) => setSelectedRole(e.target.value || null)}
            >
              <option value="">Chọn vai trò</option>
              <option value="admin">Quản trị viên</option>
              <option value="manager">Quản lý</option>
              <option value="editor">Biên tập viên</option>
              <option value="viewer">Người xem</option>
            </select>
          </div>
          
          {!selectedRole ? (
            <div className="bg-gray-50 dark:bg-gray-700 rounded-md p-8 text-center">
              <Icon.Users className="mx-auto text-gray-400" size={32} />
              <h3 className="mt-2 text-sm font-medium text-gray-900 dark:text-white">Chọn vai trò</h3>
              <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                Vui lòng chọn một vai trò để xem và quản lý quyền truy cập.
              </p>
            </div>
          ) : (
            <PermissionList
              permissions={permissions}
              onTogglePermission={handleTogglePermission}
              loading={loading}
            />
          )}
        </div>
      )}
    </div>
  );
};

export default PermissionsPage;