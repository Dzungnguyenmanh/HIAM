import React from 'react';
import { NavLink } from 'react-router-dom';
import * as Icon from 'react-feather';
import { useAuth } from '../../contexts/AuthContext';

interface SidebarProps {
  collapsed: boolean;
}

const Sidebar = ({ collapsed }: SidebarProps) => {
  const { user } = useAuth();
  
  // Get user initials for avatar
  const getInitials = () => {
    if (user?.username) {
      return user.username.substring(0, 2).toUpperCase();
    }
    return 'AD';
  };

  return (
    <aside className={`fixed top-0 left-0 h-full bg-light-card dark:bg-dark-card shadow-lg transition-all duration-300 z-10 ${
      collapsed ? 'w-16' : 'w-64'
    }`}>
      <div className="flex items-center px-4 py-5">
        <div className="flex items-center justify-center w-8 h-8 rounded-lg bg-primary-100 dark:bg-primary-900">
          <Icon.Shield size={18} className="text-primary-500" />
        </div>
        {!collapsed && (
          <div className="ml-3 font-bold text-lg text-light-text dark:text-dark-text">IAM System</div>
        )}
      </div>
      
      <div className={`px-4 py-4 border-b border-gray-200 dark:border-gray-700 ${collapsed ? 'flex justify-center' : ''}`}>
        {collapsed ? (
          <div className="w-8 h-8 rounded-full bg-primary-500 flex items-center justify-center text-white font-medium">
            {getInitials()}
          </div>
        ) : (
          <div className="flex items-center">
            <div className="w-10 h-10 rounded-full bg-primary-500 flex items-center justify-center text-white font-medium">
              {getInitials()}
            </div>
            <div className="ml-3">
              <div className="font-medium text-light-text dark:text-dark-text">{user?.username || 'Admin User'}</div>
              <div className="text-sm text-gray-500 dark:text-gray-400">{user?.email || 'admin@example.com'}</div>
            </div>
          </div>
        )}
      </div>
      
      <nav className="py-4">
        <div className={`px-4 py-2 ${collapsed ? 'sr-only' : 'text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider'}`}>
          Quản lý
        </div>
        
        <NavLink 
          to="/dashboard" 
          className={({ isActive }) => `
            flex items-center px-4 py-2 my-1 text-sm font-medium rounded-md transition-colors
            ${isActive ? 'bg-primary-50 dark:bg-primary-900 text-primary-600 dark:text-primary-300' : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800'}
            ${collapsed ? 'justify-center' : ''}
          `}
        >
          <Icon.Grid size={collapsed ? 20 : 18} />
          {!collapsed && <span className="ml-3">Bảng điều khiển</span>}
        </NavLink>
        
        <NavLink 
          to="/users" 
          className={({ isActive }) => `
            flex items-center px-4 py-2 my-1 text-sm font-medium rounded-md transition-colors
            ${isActive ? 'bg-primary-50 dark:bg-primary-900 text-primary-600 dark:text-primary-300' : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800'}
            ${collapsed ? 'justify-center' : ''}
          `}
        >
          <Icon.Users size={collapsed ? 20 : 18} />
          {!collapsed && <span className="ml-3">Người dùng</span>}
        </NavLink>
        
        <NavLink 
          to="/roles" 
          className={({ isActive }) => `
            flex items-center px-4 py-2 my-1 text-sm font-medium rounded-md transition-colors
            ${isActive ? 'bg-primary-50 dark:bg-primary-900 text-primary-600 dark:text-primary-300' : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800'}
            ${collapsed ? 'justify-center' : ''}
          `}
        >
          <Icon.Shield size={collapsed ? 20 : 18} />
          {!collapsed && <span className="ml-3">Vai trò</span>}
        </NavLink>
        
        <NavLink 
          to="/permissions" 
          className={({ isActive }) => `
            flex items-center px-4 py-2 my-1 text-sm font-medium rounded-md transition-colors
            ${isActive ? 'bg-primary-50 dark:bg-primary-900 text-primary-600 dark:text-primary-300' : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800'}
            ${collapsed ? 'justify-center' : ''}
          `}
        >
          <Icon.Key size={collapsed ? 20 : 18} />
          {!collapsed && <span className="ml-3">Quyền truy cập</span>}
        </NavLink>
        
        <div className={`mt-6 px-4 py-2 ${collapsed ? 'sr-only' : 'text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider'}`}>
          Bảo mật
        </div>
        
        <NavLink 
          to="/mfa" 
          className={({ isActive }) => `
            flex items-center px-4 py-2 my-1 text-sm font-medium rounded-md transition-colors
            ${isActive ? 'bg-primary-50 dark:bg-primary-900 text-primary-600 dark:text-primary-300' : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800'}
            ${collapsed ? 'justify-center' : ''}
          `}
        >
          <Icon.Lock size={collapsed ? 20 : 18} />
          {!collapsed && <span className="ml-3">Xác thực đa yếu tố</span>}
        </NavLink>
        
        <NavLink 
          to="/audit" 
          className={({ isActive }) => `
            flex items-center px-4 py-2 my-1 text-sm font-medium rounded-md transition-colors
            ${isActive ? 'bg-primary-50 dark:bg-primary-900 text-primary-600 dark:text-primary-300' : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800'}
            ${collapsed ? 'justify-center' : ''}
          `}
        >
          <Icon.Activity size={collapsed ? 20 : 18} />
          {!collapsed && <span className="ml-3">Nhật ký hoạt động</span>}
        </NavLink>
        
        <div className={`mt-6 px-4 py-2 ${collapsed ? 'sr-only' : 'text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider'}`}>
          Cấu hình
        </div>
        
        <NavLink 
          to="/settings" 
          className={({ isActive }) => `
            flex items-center px-4 py-2 my-1 text-sm font-medium rounded-md transition-colors
            ${isActive ? 'bg-primary-50 dark:bg-primary-900 text-primary-600 dark:text-primary-300' : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800'}
            ${collapsed ? 'justify-center' : ''}
          `}
        >
          <Icon.Settings size={collapsed ? 20 : 18} />
          {!collapsed && <span className="ml-3">Cài đặt</span>}
        </NavLink>
      </nav>
      
      <div className={`absolute bottom-0 left-0 right-0 border-t border-gray-200 dark:border-gray-700 py-4 ${collapsed ? 'px-2' : 'px-4'}`}>
        <button 
          className={`text-gray-700 dark:text-gray-300 hover:text-primary-600 dark:hover:text-primary-400 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-md py-2 transition-colors ${
            collapsed ? 'flex justify-center w-full' : 'flex items-center w-full px-3'
          }`}
          onClick={(e) => {
            e.preventDefault();
            // Logout logic here
          }}
        >
          <Icon.LogOut size={18} />
          {!collapsed && <span className="ml-3">Đăng xuất</span>}
        </button>
        
        {!collapsed && (
          <button className="mt-2 text-gray-700 dark:text-gray-300 hover:text-primary-600 dark:hover:text-primary-400 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-md py-2 px-3 flex items-center w-full">
            <Icon.HelpCircle size={18} />
            <span className="ml-3">Trợ giúp</span>
          </button>
        )}
      </div>
    </aside>
  );
};

export default Sidebar;