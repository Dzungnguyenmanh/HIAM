import React from 'react';
import * as Icon from 'react-feather';
import './DashboardPage.css';

const DashboardPage: React.FC = () => {
  return (
    <div className="dashboard-container">
      <div className="dashboard-header">
        <h1>Bảng điều khiển</h1>
        <p className="text-muted">Xin chào, Admin User. Dưới đây là tổng quan hệ thống IAM của bạn.</p>
      </div>
      
      <div className="dashboard-welcome mb-4">
        <div className="dashboard-welcome-icon">
          <Icon.Shield size={32} />
        </div>
        <div className="dashboard-welcome-content">
          <h2>Chào mừng đến với hệ thống IAM</h2>
          <p>Quản lý danh tính và quyền truy cập của người dùng một cách an toàn và hiệu quả.</p>
        </div>
      </div>
      
      <div className="row mb-4">
        <div className="col-md-3 mb-3 mb-md-0">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.Users size={20} />
            </div>
            <div className="stat-card-content">
              <div className="stat-card-value">156</div>
              <div className="stat-card-label">Người dùng</div>
            </div>
          </div>
        </div>
        <div className="col-md-3 mb-3 mb-md-0">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.Shield size={20} />
            </div>
            <div className="stat-card-content">
              <div className="stat-card-value">12</div>
              <div className="stat-card-label">Vai trò</div>
            </div>
          </div>
        </div>
        <div className="col-md-3 mb-3 mb-md-0">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.Lock size={20} />
            </div>
            <div className="stat-card-content">
              <div className="stat-card-value">85%</div>
              <div className="stat-card-label">Bật MFA</div>
            </div>
          </div>
        </div>
        <div className="col-md-3">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.Activity size={20} />
            </div>
            <div className="stat-card-content">
              <div className="stat-card-value">324</div>
              <div className="stat-card-label">Hoạt động gần đây</div>
            </div>
          </div>
        </div>
      </div>
      
      <div className="row">
        <div className="col-md-8 mb-4 mb-md-0">
          <div className="iam-card">
            <div className="iam-card-header d-flex justify-content-between align-items-center">
              <h3>Lịch sử hoạt động gần đây</h3>
              <a href="#" className="btn btn-sm btn-outline-primary">Xem tất cả</a>
            </div>
            <div className="iam-card-body">
              <div className="activity-feed">
                <div className="activity-item">
                  <div className="activity-icon">
                    <Icon.UserPlus size={16} />
                  </div>
                  <div className="activity-content">
                    <strong>Thêm người dùng mới</strong>
                    <span>Admin đã thêm người dùng 'Nguyễn Văn A'</span>
                  </div>
                  <div className="activity-time">5 phút trước</div>
                </div>
                <div className="activity-item">
                  <div className="activity-icon">
                    <Icon.Shield size={16} />
                  </div>
                  <div className="activity-content">
                    <strong>Thay đổi vai trò</strong>
                    <span>Người dùng 'Trần Thị B' được thêm vào vai trò 'Quản lý'</span>
                  </div>
                  <div className="activity-time">1 giờ trước</div>
                </div>
                <div className="activity-item">
                  <div className="activity-icon">
                    <Icon.Lock size={16} />
                  </div>
                  <div className="activity-content">
                    <strong>Thiết lập MFA</strong>
                    <span>Người dùng 'Lê Văn C' đã bật xác thực đa yếu tố</span>
                  </div>
                  <div className="activity-time">3 giờ trước</div>
                </div>
                <div className="activity-item">
                  <div className="activity-icon">
                    <Icon.AlertTriangle size={16} />
                  </div>
                  <div className="activity-content">
                    <strong>Cảnh báo bảo mật</strong>
                    <span>Phát hiện nhiều lần đăng nhập thất bại từ IP: 103.21.xx.xx</span>
                  </div>
                  <div className="activity-time">5 giờ trước</div>
                </div>
                <div className="activity-item">
                  <div className="activity-icon">
                    <Icon.Settings size={16} />
                  </div>
                  <div className="activity-content">
                    <strong>Cập nhật cài đặt</strong>
                    <span>Admin đã thay đổi cài đặt chính sách mật khẩu</span>
                  </div>
                  <div className="activity-time">1 ngày trước</div>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div className="col-md-4">
          <div className="iam-card mb-4">
            <div className="iam-card-header">
              <h3>Truy cập nhanh</h3>
            </div>
            <div className="iam-card-body">
              <div className="quick-access">
                <div className="quick-access-item" onClick={() => window.location.href = '/users'}>
                  <div className="quick-access-icon">
                    <Icon.Users size={20} />
                  </div>
                  <div className="quick-access-title">Quản lý người dùng</div>
                </div>
                <div className="quick-access-item" onClick={() => window.location.href = '/roles'}>
                  <div className="quick-access-icon">
                    <Icon.Shield size={20} />
                  </div>
                  <div className="quick-access-title">Quản lý vai trò</div>
                </div>
                <div className="quick-access-item" onClick={() => window.location.href = '/mfa'}>
                  <div className="quick-access-icon">
                    <Icon.Lock size={20} />
                  </div>
                  <div className="quick-access-title">Thiết lập MFA</div>
                </div>
                <div className="quick-access-item" onClick={() => window.location.href = '/audit'}>
                  <div className="quick-access-icon">
                    <Icon.Activity size={20} />
                  </div>
                  <div className="quick-access-title">Nhật ký hoạt động</div>
                </div>
              </div>
            </div>
          </div>
          <div className="iam-card">
            <div className="iam-card-header">
              <h3>Trạng thái hệ thống</h3>
            </div>
            <div className="iam-card-body">
              <div className="system-status">
                <div className="d-flex justify-content-between mb-2">
                  <span>API Server</span>
                  <span className="badge bg-success">Hoạt động</span>
                </div>
                <div className="d-flex justify-content-between mb-2">
                  <span>Cơ sở dữ liệu</span>
                  <span className="badge bg-success">Hoạt động</span>
                </div>
                <div className="d-flex justify-content-between mb-2">
                  <span>Redis Cache</span>
                  <span className="badge bg-success">Hoạt động</span>
                </div>
                <div className="d-flex justify-content-between mb-2">
                  <span>LDAP Connector</span>
                  <span className="badge bg-warning">Kết nối chậm</span>
                </div>
                <div className="d-flex justify-content-between">
                  <span>OAuth Provider</span>
                  <span className="badge bg-success">Hoạt động</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default DashboardPage;