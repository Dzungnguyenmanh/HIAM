import React, { useState, useRef, useEffect } from 'react';
import * as Icon from 'react-feather';
import { useAuth } from '../../contexts/AuthContext';

interface TopbarProps {
  toggleSidebar: () => void;
}

const Topbar = ({ toggleSidebar }: TopbarProps) => {
  const { user } = useAuth();
  const [notificationOpen, setNotificationOpen] = useState(false);
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const notificationRef = useRef<HTMLDivElement>(null);
  const userMenuRef = useRef<HTMLDivElement>(null);
  
  // Get user initials for avatar
  const getInitials = () => {
    if (user?.username) {
      return user.username.substring(0, 2).toUpperCase();
    }
    return 'AD';
  };
  
  // Close dropdowns when clicking outside
  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (notificationRef.current && !notificationRef.current.contains(event.target as Node)) {
        setNotificationOpen(false);
      }
      if (userMenuRef.current && !userMenuRef.current.contains(event.target as Node)) {
        setUserMenuOpen(false);
      }
    };
    
    document.addEventListener('mousedown', handleClickOutside);
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
    };
  }, []);

  return (
    <header className="bg-light-card dark:bg-dark-card border-b border-gray-200 dark:border-gray-700 h-16 flex items-center justify-between px-4 shadow-sm">
      <div className="flex items-center">
        <button 
          className="p-2 rounded-md text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors"
          onClick={toggleSidebar}
        >
          <Icon.Menu size={20} />
        </button>
        <div className="hidden md:block ml-4">
          <h4 className="text-lg font-semibold text-light-text dark:text-dark-text">IAM System</h4>
        </div>
      </div>
      
      <div className="flex items-center">
        {/* Notifications */}
        <div className="relative mr-4" ref={notificationRef}>
          <button 
            className="p-2 rounded-md text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors relative"
            onClick={() => setNotificationOpen(!notificationOpen)}
          >
            <Icon.Bell size={20} />
            <span className="absolute top-0 right-0 -mt-1 -mr-1 bg-danger-500 text-white text-xs w-5 h-5 flex items-center justify-center rounded-full">
              3
            </span>
          </button>
          
          {notificationOpen && (
            <div className="absolute right-0 mt-2 w-80 bg-white dark:bg-gray-800 rounded-md shadow-lg overflow-hidden z-20 border border-gray-200 dark:border-gray-700">
              <div className="px-4 py-3 border-b border-gray-200 dark:border-gray-700 font-medium">
                Thông báo (3)
              </div>
              
              <a href="#" className="block px-4 py-3 hover:bg-gray-50 dark:hover:bg-gray-700 border-b border-gray-200 dark:border-gray-700">
                <div className="flex">
                  <div className="mr-3 flex-shrink-0">
                    <div className="w-8 h-8 rounded-full bg-primary-100 dark:bg-primary-900 flex items-center justify-center">
                      <Icon.UserPlus size={16} className="text-primary-500" />
                    </div>
                  </div>
                  <div>
                    <div className="text-sm font-medium">Người dùng mới đăng ký</div>
                    <div className="text-xs text-gray-500 dark:text-gray-400">5 phút trước</div>
                  </div>
                </div>
              </a>
              
              <a href="#" className="block px-4 py-3 hover:bg-gray-50 dark:hover:bg-gray-700 border-b border-gray-200 dark:border-gray-700">
                <div className="flex">
                  <div className="mr-3 flex-shrink-0">
                    <div className="w-8 h-8 rounded-full bg-warning-100 dark:bg-warning-900 flex items-center justify-center">
                      <Icon.AlertTriangle size={16} className="text-warning-500" />
                    </div>
                  </div>
                  <div>
                    <div className="text-sm font-medium">Cảnh báo bảo mật</div>
                    <div className="text-xs text-gray-500 dark:text-gray-400">2 giờ trước</div>
                  </div>
                </div>
              </a>
              
              <a href="#" className="block px-4 py-3 hover:bg-gray-50 dark:hover:bg-gray-700">
                <div className="flex">
                  <div className="mr-3 flex-shrink-0">
                    <div className="w-8 h-8 rounded-full bg-primary-100 dark:bg-primary-900 flex items-center justify-center">
                      <Icon.Settings size={16} className="text-primary-500" />
                    </div>
                  </div>
                  <div>
                    <div className="text-sm font-medium">Cập nhật hệ thống</div>
                    <div className="text-xs text-gray-500 dark:text-gray-400">1 ngày trước</div>
                  </div>
                </div>
              </a>
              
              <div className="px-4 py-2 border-t border-gray-200 dark:border-gray-700">
                <a href="#" className="block text-center text-sm text-primary-500 hover:text-primary-600 dark:text-primary-400 dark:hover:text-primary-300">
                  Xem tất cả thông báo
                </a>
              </div>
            </div>
          )}
        </div>
        
        {/* User Menu */}
        <div className="relative" ref={userMenuRef}>
          <button 
            className="flex items-center space-x-2 rounded-md hover:bg-gray-100 dark:hover:bg-gray-800 p-2 transition-colors"
            onClick={() => setUserMenuOpen(!userMenuOpen)}
          >
            <div className="w-8 h-8 rounded-full bg-primary-500 flex items-center justify-center text-white font-medium">
              {getInitials()}
            </div>
            <div className="hidden md:block">
              <div className="text-sm font-medium text-light-text dark:text-dark-text">
                {user?.username || 'Admin User'}
              </div>
            </div>
            <Icon.ChevronDown size={16} className="text-gray-500 dark:text-gray-400" />
          </button>
          
          {userMenuOpen && (
            <div className="absolute right-0 mt-2 w-56 bg-white dark:bg-gray-800 rounded-md shadow-lg overflow-hidden z-20 border border-gray-200 dark:border-gray-700">
              <a 
                href="#" 
                className="block px-4 py-2 text-sm text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 flex items-center border-b border-gray-200 dark:border-gray-700"
              >
                <Icon.User size={16} className="mr-2 text-gray-500 dark:text-gray-400" /> 
                Hồ sơ
              </a>
              <a 
                href="#" 
                className="block px-4 py-2 text-sm text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 flex items-center border-b border-gray-200 dark:border-gray-700"
              >
                <Icon.Settings size={16} className="mr-2 text-gray-500 dark:text-gray-400" /> 
                Cài đặt
              </a>
              <a 
                href="#" 
                className="block px-4 py-2 text-sm text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 flex items-center"
              >
                <Icon.LogOut size={16} className="mr-2 text-gray-500 dark:text-gray-400" /> 
                Đăng xuất
              </a>
            </div>
          )}
        </div>
      </div>
    </header>
  );
};

export default Topbar;