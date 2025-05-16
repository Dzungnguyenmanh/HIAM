import React from 'react';
import { NavLink } from 'react-router-dom';
import * as Icon from 'react-feather';

interface SidebarProps {
  collapsed: boolean;
}

const Sidebar: React.FC<SidebarProps> = ({ collapsed }) => {
  return (
    <aside className="iam-sidebar">
      <div className="sidebar-logo">
        <div className="sidebar-logo-icon">
          <Icon.Shield size={24} color="#0d6efd" />
        </div>
        <div className="sidebar-logo-text">IAM System</div>
      </div>
      
      <div className="sidebar-user">
        <div className="sidebar-user-avatar">
          <span>AD</span>
        </div>
        <div className="sidebar-user-details">
          <div className="sidebar-user-name">Admin User</div>
          <div className="sidebar-user-email">admin@example.com</div>
        </div>
      </div>
      
      <nav className="sidebar-nav">
        <div className="sidebar-section-header">
          <span className="sidebar-header-text">Quản lý</span>
        </div>
        
        <div className="sidebar-nav-item">
          <NavLink to="/dashboard" className="sidebar-nav-link">
            <Icon.Grid className="sidebar-nav-icon" />
            <span className="nav-item-text">Bảng điều khiển</span>
          </NavLink>
        </div>
        
        <div className="sidebar-nav-item">
          <NavLink to="/users" className="sidebar-nav-link">
            <Icon.Users className="sidebar-nav-icon" />
            <span className="nav-item-text">Người dùng</span>
          </NavLink>
        </div>
        
        <div className="sidebar-nav-item">
          <NavLink to="/roles" className="sidebar-nav-link">
            <Icon.Shield className="sidebar-nav-icon" />
            <span className="nav-item-text">Vai trò</span>
          </NavLink>
        </div>
        
        <div className="sidebar-section-header">
          <span className="sidebar-header-text">Bảo mật</span>
        </div>
        
        <div className="sidebar-nav-item">
          <NavLink to="/mfa" className="sidebar-nav-link">
            <Icon.Lock className="sidebar-nav-icon" />
            <span className="nav-item-text">Xác thực đa yếu tố</span>
          </NavLink>
        </div>
        
        <div className="sidebar-nav-item">
          <NavLink to="/audit" className="sidebar-nav-link">
            <Icon.Activity className="sidebar-nav-icon" />
            <span className="nav-item-text">Nhật ký hoạt động</span>
          </NavLink>
        </div>
        
        <div className="sidebar-section-header">
          <span className="sidebar-header-text">Cấu hình</span>
        </div>
        
        <div className="sidebar-nav-item">
          <NavLink to="/settings" className="sidebar-nav-link">
            <Icon.Settings className="sidebar-nav-icon" />
            <span className="nav-item-text">Cài đặt</span>
          </NavLink>
        </div>
      </nav>
      
      <div className="sidebar-footer">
        <a href="#" onClick={(e) => {
          e.preventDefault();
          // Logout logic here
        }}>
          <Icon.LogOut size={16} className="me-2" />
          <span className="sidebar-footer-text">Đăng xuất</span>
        </a>
        <a href="/help">
          <Icon.HelpCircle size={16} className="me-2" />
          <span className="sidebar-footer-text">Trợ giúp</span>
        </a>
      </div>
    </aside>
  );
};

export default Sidebar;