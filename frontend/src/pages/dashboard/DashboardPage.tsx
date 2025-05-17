import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import * as Icon from 'react-feather';
import { useAuth } from '../../contexts/AuthContext';
import useDashboardStats from '../../hooks/useDashboardStats';
import './DashboardPage.css';

// Component hiển thị icon dựa trên loại hoạt động
const ActivityIcon: React.FC<{ type: string }> = ({ type }) => {
  switch (type) {
    case 'user_added':
      return <Icon.UserPlus size={16} />;
    case 'role_changed':
      return <Icon.Shield size={16} />;
    case 'mfa_setup':
      return <Icon.Lock size={16} />;
    case 'security_alert':
      return <Icon.AlertTriangle size={16} />;
    case 'settings_updated':
      return <Icon.Settings size={16} />;
    case 'login_attempt':
      return <Icon.LogIn size={16} />;
    default:
      return <Icon.Activity size={16} />;
  }
};

// Component hiển thị trạng thái hệ thống
const StatusBadge: React.FC<{ status: 'up' | 'down' | 'degraded' }> = ({ status }) => {
  let badgeClass = '';
  let text = '';

  switch (status) {
    case 'up':
      badgeClass = 'bg-success';
      text = 'Hoạt động';
      break;
    case 'down':
      badgeClass = 'bg-danger';
      text = 'Ngừng hoạt động';
      break;
    case 'degraded':
      badgeClass = 'bg-warning';
      text = 'Kết nối chậm';
      break;
    default:
      badgeClass = 'bg-secondary';
      text = 'Không xác định';
  }

  return <span className={`badge ${badgeClass}`}>{text}</span>;
};

const DashboardPage: React.FC = () => {
  const navigate = useNavigate();
  const { user } = useAuth();
  const { 
    stats, 
    recentActivities, 
    activitiesLoading, 
    activitiesError, 
    formatTimeAgo,
    refreshStats,
    refreshActivities
  } = useDashboardStats();
  
  // Thêm state để theo dõi khi nào refresh
  const [isRefreshing, setIsRefreshing] = useState(false);

  // Hàm làm mới dữ liệu
  const handleRefresh = async () => {
    setIsRefreshing(true);
    await Promise.all([refreshStats(), refreshActivities()]);
    setTimeout(() => setIsRefreshing(false), 500); // Đảm bảo người dùng thấy được hiệu ứng loading
  };

  return (
    <div className="dashboard-container">
      <div className="dashboard-header d-flex justify-content-between align-items-center">
        <div>
          <h1>Bảng điều khiển</h1>
          <p className="text-muted">Xin chào, {user?.username || 'Admin User'}. Dưới đây là tổng quan hệ thống IAM của bạn.</p>
        </div>
        <button 
          className="btn btn-outline-primary" 
          onClick={handleRefresh}
          disabled={isRefreshing || stats.isLoading}
        >
          {isRefreshing ? (
            <><span className="spinner-border spinner-border-sm me-2" role="status" aria-hidden="true"></span>Đang làm mới</>
          ) : (
            <><Icon.RefreshCw size={16} className="me-2" />Làm mới</>
          )}
        </button>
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
      
      {/* Hiển thị thông báo lỗi nếu có */}
      {stats.error && (
        <div className="alert alert-danger mb-4">
          <Icon.AlertCircle size={16} className="me-2" />
          {stats.error}
        </div>
      )}
      
      <div className="row mb-4">
        <div className="col-md-3 mb-3 mb-md-0">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.Users size={20} />
            </div>
            <div className="stat-card-content">
              {stats.isLoading ? (
                <div className="stat-card-value placeholder-glow">
                  <span className="placeholder col-8"></span>
                </div>
              ) : (
                <div className="stat-card-value">{stats.userCount}</div>
              )}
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
              {stats.isLoading ? (
                <div className="stat-card-value placeholder-glow">
                  <span className="placeholder col-8"></span>
                </div>
              ) : (
                <div className="stat-card-value">{stats.roleCount}</div>
              )}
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
              {stats.isLoading ? (
                <div className="stat-card-value placeholder-glow">
                  <span className="placeholder col-8"></span>
                </div>
              ) : (
                <div className="stat-card-value">{stats.mfaPercentage}%</div>
              )}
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
              {stats.isLoading ? (
                <div className="stat-card-value placeholder-glow">
                  <span className="placeholder col-8"></span>
                </div>
              ) : (
                <div className="stat-card-value">{stats.recentActivitiesCount}</div>
              )}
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
              <a href="#" onClick={() => navigate('/audit')} className="btn btn-sm btn-outline-primary">Xem tất cả</a>
            </div>
            <div className="iam-card-body">
              {activitiesError && (
                <div className="alert alert-danger">
                  <Icon.AlertCircle size={16} className="me-2" />
                  {activitiesError}
                </div>
              )}
              
              {activitiesLoading ? (
                <div className="placeholder-glow">
                  {[...Array(5)].map((_, i) => (
                    <div key={i} className="activity-item placeholder">
                      <div className="activity-icon">
                        <span className="placeholder col-12 rounded-circle"></span>
                      </div>
                      <div className="activity-content">
                        <span className="placeholder col-4 mb-2"></span>
                        <span className="placeholder col-8"></span>
                      </div>
                      <div className="activity-time">
                        <span className="placeholder col-12"></span>
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="activity-feed">
                  {recentActivities.length === 0 ? (
                    <div className="text-center py-4">
                      <Icon.AlertCircle size={36} className="text-muted mb-3" />
                      <p className="mb-0">Không có hoạt động nào gần đây</p>
                    </div>
                  ) : (
                    recentActivities.map((activity) => (
                      <div key={activity.id} className="activity-item">
                        <div className="activity-icon">
                          <ActivityIcon type={activity.type} />
                        </div>
                        <div className="activity-content">
                          <strong>
                            {activity.type === 'user_added' && 'Thêm người dùng mới'}
                            {activity.type === 'role_changed' && 'Thay đổi vai trò'}
                            {activity.type === 'mfa_setup' && 'Thiết lập MFA'}
                            {activity.type === 'security_alert' && 'Cảnh báo bảo mật'}
                            {activity.type === 'settings_updated' && 'Cập nhật cài đặt'}
                            {activity.type === 'login_attempt' && 'Đăng nhập'}
                          </strong>
                          <span>{activity.description}</span>
                        </div>
                        <div className="activity-time">{formatTimeAgo(activity.timestamp)}</div>
                      </div>
                    ))
                  )}
                </div>
              )}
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
                <div className="quick-access-item" onClick={() => navigate('/users')}>
                  <div className="quick-access-icon">
                    <Icon.Users size={20} />
                  </div>
                  <div className="quick-access-title">Quản lý người dùng</div>
                </div>
                <div className="quick-access-item" onClick={() => navigate('/roles')}>
                  <div className="quick-access-icon">
                    <Icon.Shield size={20} />
                  </div>
                  <div className="quick-access-title">Quản lý vai trò</div>
                </div>
                <div className="quick-access-item" onClick={() => navigate('/mfa')}>
                  <div className="quick-access-icon">
                    <Icon.Lock size={20} />
                  </div>
                  <div className="quick-access-title">Thiết lập MFA</div>
                </div>
                <div className="quick-access-item" onClick={() => navigate('/audit')}>
                  <div className="quick-access-icon">
                    <Icon.Activity size={20} />
                  </div>
                  <div className="quick-access-title">Nhật ký hoạt động</div>
                </div>
              </div>
            </div>
          </div>
          <div className="iam-card">
            <div className="iam-card-header d-flex justify-content-between align-items-center">
              <h3>Trạng thái hệ thống</h3>
              {stats.isLoading && <span className="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span>}
            </div>
            <div className="iam-card-body">
              {stats.isLoading ? (
                <div className="system-status placeholder-glow">
                  {[...Array(5)].map((_, i) => (
                    <div key={i} className="d-flex justify-content-between mb-2">
                      <span className="placeholder col-5"></span>
                      <span className="placeholder col-3"></span>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="system-status">
                  <div className="d-flex justify-content-between mb-2">
                    <span>API Server</span>
                    <StatusBadge status={stats.systemStatus.apiServer} />
                  </div>
                  <div className="d-flex justify-content-between mb-2">
                    <span>Cơ sở dữ liệu</span>
                    <StatusBadge status={stats.systemStatus.database} />
                  </div>
                  <div className="d-flex justify-content-between mb-2">
                    <span>Redis Cache</span>
                    <StatusBadge status={stats.systemStatus.redisCache} />
                  </div>
                  <div className="d-flex justify-content-between mb-2">
                    <span>LDAP Connector</span>
                    <StatusBadge status={stats.systemStatus.ldapConnector} />
                  </div>
                  <div className="d-flex justify-content-between">
                    <span>OAuth Provider</span>
                    <StatusBadge status={stats.systemStatus.oauthProvider} />
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default DashboardPage;