import React from 'react';
import * as Icon from 'react-feather';

interface TopbarProps {
  toggleSidebar: () => void;
}

const Topbar: React.FC<TopbarProps> = ({ toggleSidebar }) => {
  return (
    <header className="iam-topbar">
      <div className="d-flex align-items-center">
        <button className="iam-sidebar-toggle" onClick={toggleSidebar}>
          <Icon.Menu size={20} />
        </button>
        <div className="d-none d-md-block">
          <h4 className="mb-0">IAM System</h4>
        </div>
      </div>
      <div className="d-flex align-items-center">
        <div className="dropdown me-3">
          <a href="#" className="position-relative text-secondary" role="button" data-bs-toggle="dropdown">
            <Icon.Bell size={20} />
            <span className="position-absolute top-0 start-100 translate-middle badge rounded-pill bg-danger">
              3
            </span>
          </a>
          <div className="dropdown-menu dropdown-menu-end">
            <div className="dropdown-header">Thông báo (3)</div>
            <a className="dropdown-item" href="#">
              <div className="d-flex">
                <div className="me-3">
                  <Icon.UserPlus size={16} className="text-primary" />
                </div>
                <div>
                  <div>Người dùng mới đăng ký</div>
                  <small className="text-muted">5 phút trước</small>
                </div>
              </div>
            </a>
            <a className="dropdown-item" href="#">
              <div className="d-flex">
                <div className="me-3">
                  <Icon.AlertTriangle size={16} className="text-warning" />
                </div>
                <div>
                  <div>Cảnh báo bảo mật</div>
                  <small className="text-muted">2 giờ trước</small>
                </div>
              </div>
            </a>
            <a className="dropdown-item" href="#">
              <div className="d-flex">
                <div className="me-3">
                  <Icon.Settings size={16} className="text-info" />
                </div>
                <div>
                  <div>Cập nhật hệ thống</div>
                  <small className="text-muted">1 ngày trước</small>
                </div>
              </div>
            </a>
            <div className="dropdown-divider"></div>
            <a className="dropdown-item text-center" href="#">Xem tất cả thông báo</a>
          </div>
        </div>
        
        <div className="dropdown">
          <a href="#" className="d-flex align-items-center text-decoration-none dropdown-toggle" id="userDropdown" role="button" data-bs-toggle="dropdown">
            <div className="sidebar-user-avatar me-2">AD</div>
            <div className="d-none d-md-block">
              <div className="fw-bold">Admin User</div>
            </div>
          </a>
          <div className="dropdown-menu dropdown-menu-end" aria-labelledby="userDropdown">
            <a className="dropdown-item" href="#">
              <Icon.User size={16} className="me-2" /> Hồ sơ
            </a>
            <a className="dropdown-item" href="#">
              <Icon.Settings size={16} className="me-2" /> Cài đặt
            </a>
            <div className="dropdown-divider"></div>
            <a className="dropdown-item" href="#">
              <Icon.LogOut size={16} className="me-2" /> Đăng xuất
            </a>
          </div>
        </div>
      </div>
    </header>
  );
};

export default Topbar;