import React from 'react';
import * as Icon from 'react-feather';
import './RolesPage.css';

const RolesPage: React.FC = () => {
  return (
    <div className="roles-management-container">
      <div className="dashboard-header">
        <div className="row align-items-center">
          <div className="col-md-6">
            <h1>Quản lý vai trò</h1>
            <p className="text-muted">Quản lý vai trò và quyền trong hệ thống</p>
          </div>
          <div className="col-md-6 text-md-end">
            <button type="button" className="btn btn-primary" data-bs-toggle="modal" data-bs-target="#addRoleModal">
              <Icon.PlusCircle size={16} className="me-2" /> Thêm vai trò
            </button>
            <div className="btn-group ms-2" role="group">
              <button type="button" className="btn btn-outline-secondary dropdown-toggle" data-bs-toggle="dropdown">
                <Icon.MoreHorizontal size={16} />
              </button>
              <ul className="dropdown-menu dropdown-menu-end">
                <li><a className="dropdown-item" href="#"><Icon.Upload size={16} className="me-2" /> Nhập vai trò</a></li>
                <li><a className="dropdown-item" href="#"><Icon.Download size={16} className="me-2" /> Xuất vai trò</a></li>
                <li><hr className="dropdown-divider" /></li>
                <li><a className="dropdown-item" href="#"><Icon.RefreshCw size={16} className="me-2" /> Làm mới</a></li>
              </ul>
            </div>
          </div>
        </div>
      </div>

      <div className="row mb-4">
        <div className="col-lg-4 col-md-6 mb-4">
          <div className="role-card">
            <div className="role-card-header">
              <h3>Quản trị viên</h3>
              <div className="role-actions">
                <button className="btn btn-sm btn-outline-secondary me-2" data-bs-toggle="tooltip" title="Chỉnh sửa">
                  <Icon.Edit2 size={14} />
                </button>
                <button className="btn btn-sm btn-outline-secondary" data-bs-toggle="tooltip" title="Xóa">
                  <Icon.Trash2 size={14} />
                </button>
              </div>
            </div>
            <div className="role-card-body">
              <div className="role-description">
                Quản trị viên có toàn quyền trên hệ thống, bao gồm quản lý người dùng, vai trò và thiết lập hệ thống.
              </div>
              <div className="role-stats mt-3">
                <div className="d-flex justify-content-between">
                  <span>Người dùng:</span>
                  <span>4</span>
                </div>
                <div className="d-flex justify-content-between">
                  <span>Quyền:</span>
                  <span>24</span>
                </div>
              </div>
              <div className="mt-3">
                <button className="btn btn-sm btn-outline-primary w-100" data-bs-toggle="modal" data-bs-target="#manageRoleUsersModal">
                  <Icon.Users size={14} className="me-2" /> Gán người dùng
                </button>
              </div>
            </div>
          </div>
        </div>

        <div className="col-lg-4 col-md-6 mb-4">
          <div className="role-card">
            <div className="role-card-header">
              <h3>Quản lý</h3>
              <div className="role-actions">
                <button className="btn btn-sm btn-outline-secondary me-2" data-bs-toggle="tooltip" title="Chỉnh sửa">
                  <Icon.Edit2 size={14} />
                </button>
                <button className="btn btn-sm btn-outline-secondary" data-bs-toggle="tooltip" title="Xóa">
                  <Icon.Trash2 size={14} />
                </button>
              </div>
            </div>
            <div className="role-card-body">
              <div className="role-description">
                Quản lý có quyền quản lý người dùng, xem báo cáo và một số cài đặt hệ thống giới hạn.
              </div>
              <div className="role-stats mt-3">
                <div className="d-flex justify-content-between">
                  <span>Người dùng:</span>
                  <span>12</span>
                </div>
                <div className="d-flex justify-content-between">
                  <span>Quyền:</span>
                  <span>18</span>
                </div>
              </div>
              <div className="mt-3">
                <button className="btn btn-sm btn-outline-primary w-100" data-bs-toggle="modal" data-bs-target="#manageRoleUsersModal">
                  <Icon.Users size={14} className="me-2" /> Gán người dùng
                </button>
              </div>
            </div>
          </div>
        </div>

        <div className="col-lg-4 col-md-6 mb-4">
          <div className="role-card">
            <div className="role-card-header">
              <h3>Người dùng</h3>
              <div className="role-actions">
                <button className="btn btn-sm btn-outline-secondary me-2" data-bs-toggle="tooltip" title="Chỉnh sửa">
                  <Icon.Edit2 size={14} />
                </button>
                <button className="btn btn-sm btn-outline-secondary" data-bs-toggle="tooltip" title="Xóa">
                  <Icon.Trash2 size={14} />
                </button>
              </div>
            </div>
            <div className="role-card-body">
              <div className="role-description">
                Người dùng tiêu chuẩn có thể truy cập các tính năng cơ bản của hệ thống.
              </div>
              <div className="role-stats mt-3">
                <div className="d-flex justify-content-between">
                  <span>Người dùng:</span>
                  <span>135</span>
                </div>
                <div className="d-flex justify-content-between">
                  <span>Quyền:</span>
                  <span>8</span>
                </div>
              </div>
              <div className="mt-3">
                <button className="btn btn-sm btn-outline-primary w-100" data-bs-toggle="modal" data-bs-target="#manageRoleUsersModal">
                  <Icon.Users size={14} className="me-2" /> Gán người dùng
                </button>
              </div>
            </div>
          </div>
        </div>

        <div className="col-lg-4 col-md-6 mb-4">
          <div className="role-card">
            <div className="role-card-header">
              <h3>Khách</h3>
              <div className="role-actions">
                <button className="btn btn-sm btn-outline-secondary me-2" data-bs-toggle="tooltip" title="Chỉnh sửa">
                  <Icon.Edit2 size={14} />
                </button>
                <button className="btn btn-sm btn-outline-secondary" data-bs-toggle="tooltip" title="Xóa">
                  <Icon.Trash2 size={14} />
                </button>
              </div>
            </div>
            <div className="role-card-body">
              <div className="role-description">
                Khách chỉ có quyền truy cập đọc vào một số tính năng giới hạn của hệ thống.
              </div>
              <div className="role-stats mt-3">
                <div className="d-flex justify-content-between">
                  <span>Người dùng:</span>
                  <span>5</span>
                </div>
                <div className="d-flex justify-content-between">
                  <span>Quyền:</span>
                  <span>4</span>
                </div>
              </div>
              <div className="mt-3">
                <button className="btn btn-sm btn-outline-primary w-100" data-bs-toggle="modal" data-bs-target="#manageRoleUsersModal">
                  <Icon.Users size={14} className="me-2" /> Gán người dùng
                </button>
              </div>
            </div>
          </div>
        </div>

        <div className="col-lg-4 col-md-6 mb-4">
          <div className="role-card add-role-card">
            <div className="text-center py-5">
              <Icon.PlusCircle size={48} className="mb-3" />
              <h3>Thêm vai trò mới</h3>
              <p className="text-muted">Tạo một vai trò mới với quyền tùy chỉnh</p>
              <button className="btn btn-primary mt-2" data-bs-toggle="modal" data-bs-target="#addRoleModal">
                <Icon.Plus size={16} className="me-2" /> Thêm vai trò
              </button>
            </div>
          </div>
        </div>
      </div>

      <div className="iam-card">
        <div className="iam-card-header d-flex justify-content-between align-items-center">
          <h3>Quyền hệ thống</h3>
          <button className="btn btn-sm btn-outline-primary">
            <Icon.PlusCircle size={16} className="me-2" /> Thêm quyền
          </button>
        </div>
        <div className="iam-card-body">
          <div className="permission-group mb-4">
            <h4 className="permission-title">Quản lý người dùng</h4>
            <div className="permission-item">
              <div>
                <div className="permission-item-title">Xem danh sách người dùng</div>
                <div className="permission-description">Xem thông tin cơ bản của tất cả người dùng</div>
              </div>
              <div className="role-permissions">
                <span className="role-badge admin me-1">Quản trị viên</span>
                <span className="role-badge manager me-1">Quản lý</span>
                <span className="role-badge user me-1">Người dùng</span>
              </div>
            </div>
            <div className="permission-item">
              <div>
                <div className="permission-item-title">Tạo người dùng mới</div>
                <div className="permission-description">Tạo tài khoản người dùng mới trong hệ thống</div>
              </div>
              <div className="role-permissions">
                <span className="role-badge admin me-1">Quản trị viên</span>
                <span className="role-badge manager me-1">Quản lý</span>
              </div>
            </div>
            <div className="permission-item">
              <div>
                <div className="permission-item-title">Chỉnh sửa người dùng</div>
                <div className="permission-description">Sửa thông tin của người dùng hiện có</div>
              </div>
              <div className="role-permissions">
                <span className="role-badge admin me-1">Quản trị viên</span>
                <span className="role-badge manager me-1">Quản lý</span>
              </div>
            </div>
            <div className="permission-item">
              <div>
                <div className="permission-item-title">Xóa người dùng</div>
                <div className="permission-description">Xóa vĩnh viễn tài khoản người dùng</div>
              </div>
              <div className="role-permissions">
                <span className="role-badge admin me-1">Quản trị viên</span>
              </div>
            </div>
          </div>

          <div className="permission-group">
            <h4 className="permission-title">Quản lý vai trò</h4>
            <div className="permission-item">
              <div>
                <div className="permission-item-title">Xem vai trò</div>
                <div className="permission-description">Xem danh sách và chi tiết các vai trò</div>
              </div>
              <div className="role-permissions">
                <span className="role-badge admin me-1">Quản trị viên</span>
                <span className="role-badge manager me-1">Quản lý</span>
              </div>
            </div>
            <div className="permission-item">
              <div>
                <div className="permission-item-title">Quản lý vai trò</div>
                <div className="permission-description">Tạo, chỉnh sửa và xóa vai trò</div>
              </div>
              <div className="role-permissions">
                <span className="role-badge admin me-1">Quản trị viên</span>
              </div>
            </div>
            <div className="permission-item">
              <div>
                <div className="permission-item-title">Gán vai trò</div>
                <div className="permission-description">Gán vai trò cho người dùng</div>
              </div>
              <div className="role-permissions">
                <span className="role-badge admin me-1">Quản trị viên</span>
                <span className="role-badge manager me-1">Quản lý</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default RolesPage;