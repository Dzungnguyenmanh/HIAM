import React, { useState } from 'react';
import * as Icon from 'react-feather';
import './UsersPage.css';

const UsersPage: React.FC = () => {
  const [selectedUserId, setSelectedUserId] = useState<string | null>(null);
  const [showUserDetail, setShowUserDetail] = useState(false);
  const [activeDetailTab, setActiveDetailTab] = useState('overview');
  const [selectedUsers, setSelectedUsers] = useState<string[]>([]);
  const [showAdvancedFilters, setShowAdvancedFilters] = useState(false);

  const handleViewUser = (userId: string) => {
    setSelectedUserId(userId);
    setShowUserDetail(true);
  };

  const handleBackToList = () => {
    setShowUserDetail(false);
    setSelectedUserId(null);
  };

  const handleSelectUser = (userId: string, isChecked: boolean) => {
    if (isChecked) {
      setSelectedUsers([...selectedUsers, userId]);
    } else {
      setSelectedUsers(selectedUsers.filter(id => id !== userId));
    }
  };

  const handleSelectAllUsers = (isChecked: boolean) => {
    if (isChecked) {
      // In a real app, you would get all user IDs from your data
      setSelectedUsers(['1', '2', '3', '4', '5']);
    } else {
      setSelectedUsers([]);
    }
  };

  const handleCancelSelection = () => {
    setSelectedUsers([]);
  };

  return (
    <div className="user-management-container">
      {/* Main View (User List) */}
      {!showUserDetail ? (
        <>
          {/* Page Header */}
          <div className="dashboard-header">
            <div className="row align-items-center">
              <div className="col-md-6">
                <h1>Quản lý người dùng</h1>
                <p className="text-muted">Quản lý người dùng và phân quyền truy cập</p>
              </div>
              <div className="col-md-6 text-md-end">
                <button type="button" className="btn btn-primary" data-bs-toggle="modal" data-bs-target="#addUserModal">
                  <Icon.UserPlus size={16} className="me-2" /> Thêm người dùng
                </button>
                <div className="btn-group ms-2" role="group">
                  <button type="button" className="btn btn-outline-secondary dropdown-toggle" data-bs-toggle="dropdown" aria-expanded="false">
                    <Icon.MoreHorizontal size={16} />
                  </button>
                  <ul className="dropdown-menu dropdown-menu-end">
                    <li><a className="dropdown-item" href="#"><Icon.Upload size={16} className="me-2" /> Nhập người dùng</a></li>
                    <li><a className="dropdown-item" href="#"><Icon.Download size={16} className="me-2" /> Xuất người dùng</a></li>
                    <li><hr className="dropdown-divider" /></li>
                    <li><a className="dropdown-item" href="#"><Icon.RefreshCw size={16} className="me-2" /> Làm mới</a></li>
                  </ul>
                </div>
              </div>
            </div>
          </div>

          {/* Batch Action Bar (appears when selecting multiple users) */}
          {selectedUsers.length > 0 && (
            <div className="batch-action-bar d-flex justify-content-between align-items-center">
              <div>
                <span>{selectedUsers.length}</span> người dùng được chọn
              </div>
              <div>
                <button className="btn btn-sm btn-light me-2">Kích hoạt</button>
                <button className="btn btn-sm btn-light me-2">Vô hiệu hóa</button>
                <button className="btn btn-sm btn-light me-2">Xóa</button>
                <button className="btn btn-sm btn-light" onClick={handleCancelSelection}>Hủy</button>
              </div>
            </div>
          )}

          {/* User Filters */}
          <div className="iam-card mb-4">
            <div className="iam-card-body">
              <div className="row">
                <div className="col-md-8 mb-3 mb-md-0">
                  <label htmlFor="userSearch" className="form-label">Tìm kiếm người dùng</label>
                  <div className="input-group">
                    <span className="input-group-text"><Icon.Search size={16} /></span>
                    <input type="text" className="form-control" id="userSearch" placeholder="Tên, email hoặc ID" />
                    <button 
                      className="btn btn-outline-secondary" 
                      type="button" 
                      onClick={() => setShowAdvancedFilters(!showAdvancedFilters)}
                    >
                      <Icon.Sliders size={16} />
                    </button>
                  </div>
                </div>
                <div className="col-md-2 mb-3 mb-md-0">
                  <label htmlFor="roleFilter" className="form-label">Vai trò</label>
                  <select className="form-select" id="roleFilter">
                    <option value="">Tất cả</option>
                    <option value="admin">Quản trị viên</option>
                    <option value="user">Người dùng</option>
                    <option value="manager">Quản lý</option>
                    <option value="guest">Khách</option>
                  </select>
                </div>
                <div className="col-md-2 mb-3 mb-md-0">
                  <label htmlFor="statusFilter" className="form-label">Trạng thái</label>
                  <select className="form-select" id="statusFilter">
                    <option value="">Tất cả</option>
                    <option value="active">Đang hoạt động</option>
                    <option value="inactive">Không hoạt động</option>
                    <option value="locked">Đã khóa</option>
                  </select>
                </div>
              </div>

              {/* Active Filters Tags */}
              <div className="user-filter-tags"></div>

              {/* Advanced Search Panel */}
              {showAdvancedFilters && (
                <div className="advanced-filters-panel">
                  <div className="row">
                    <div className="col-md-4 mb-3">
                      <label htmlFor="departmentFilter" className="form-label">Phòng ban</label>
                      <select className="form-select" id="departmentFilter">
                        <option value="">Tất cả phòng ban</option>
                        <option value="it">CNTT</option>
                        <option value="hr">Nhân sự</option>
                        <option value="finance">Tài chính</option>
                        <option value="marketing">Marketing</option>
                        <option value="operations">Vận hành</option>
                      </select>
                    </div>
                    <div className="col-md-4 mb-3">
                      <label htmlFor="locationFilter" className="form-label">Vị trí</label>
                      <select className="form-select" id="locationFilter">
                        <option value="">Tất cả vị trí</option>
                        <option value="hcm">TP. Hồ Chí Minh</option>
                        <option value="hanoi">Hà Nội</option>
                        <option value="danang">Đà Nẵng</option>
                        <option value="remote">Từ xa</option>
                      </select>
                    </div>
                    <div className="col-md-4 mb-3">
                      <label htmlFor="mfaFilter" className="form-label">Trạng thái MFA</label>
                      <select className="form-select" id="mfaFilter">
                        <option value="">Tất cả</option>
                        <option value="enabled">Đã bật</option>
                        <option value="disabled">Đã tắt</option>
                      </select>
                    </div>
                  </div>
                  <div className="d-flex justify-content-end">
                    <button type="button" className="btn btn-outline-secondary me-2">Đặt lại</button>
                    <button type="button" className="btn btn-primary">Áp dụng bộ lọc</button>
                  </div>
                </div>
              )}
              
              <a 
                href="#" 
                className="toggle-advanced-filters"
                onClick={(e) => {
                  e.preventDefault();
                  setShowAdvancedFilters(!showAdvancedFilters);
                }}
              >
                {showAdvancedFilters ? 'Ẩn bộ lọc nâng cao' : 'Hiện bộ lọc nâng cao'}
              </a>
            </div>
          </div>

          {/* User List */}
          <div className="iam-card">
            <div className="iam-card-body">
              <div className="table-responsive">
                <table className="user-table" id="userTable">
                  <thead>
                    <tr>
                      <th width="40">
                        <div className="form-check">
                          <input 
                            className="form-check-input" 
                            type="checkbox" 
                            id="selectAllUsers" 
                            onChange={(e) => handleSelectAllUsers(e.target.checked)}
                            checked={selectedUsers.length === 5} // In a real app, compare with total users count
                          />
                        </div>
                      </th>
                      <th>Người dùng</th>
                      <th>Vai trò</th>
                      <th>Phòng ban</th>
                      <th>Trạng thái</th>
                      <th>MFA</th>
                      <th>Đăng nhập cuối</th>
                      <th width="120">Thao tác</th>
                    </tr>
                  </thead>
                  <tbody>
                    {/* User Row 1 */}
                    <tr>
                      <td>
                        <div className="form-check">
                          <input 
                            className="form-check-input" 
                            type="checkbox" 
                            checked={selectedUsers.includes('1')}
                            onChange={(e) => handleSelectUser('1', e.target.checked)}
                          />
                        </div>
                      </td>
                      <td>
                        <div className="d-flex align-items-center">
                          <div className="user-avatar me-2" style={{ backgroundColor: '#4361ee' }}>NA</div>
                          <div>
                            <div>Nguyễn Văn An</div>
                            <div className="text-muted small">an.nguyen@example.com</div>
                          </div>
                        </div>
                      </td>
                      <td>
                        <span className="role-badge admin">Quản trị viên</span>
                      </td>
                      <td>CNTT</td>
                      <td>
                        <span className="user-status active">Đang hoạt động</span>
                      </td>
                      <td>
                        <Icon.CheckCircle className="text-success" size={16} /> TOTP
                      </td>
                      <td>5 phút trước</td>
                      <td>
                        <div className="btn-group">
                          <button 
                            type="button" 
                            className="btn btn-sm btn-outline-secondary" 
                            onClick={() => handleViewUser('1')}
                          >
                            <Icon.Eye size={16} />
                          </button>
                          <button type="button" className="btn btn-sm btn-outline-secondary">
                            <Icon.Edit size={16} />
                          </button>
                          <button type="button" className="btn btn-sm btn-outline-secondary dropdown-toggle dropdown-toggle-split" data-bs-toggle="dropdown" aria-expanded="false">
                            <span className="visually-hidden">Xem thêm</span>
                          </button>
                          <ul className="dropdown-menu dropdown-menu-end">
                            <li><a className="dropdown-item" href="#"><Icon.Shield size={16} className="me-2" /> Quản lý quyền</a></li>
                            <li><a className="dropdown-item" href="#"><Icon.Key size={16} className="me-2" /> Đặt lại mật khẩu</a></li>
                            <li><a className="dropdown-item" href="#"><Icon.Lock size={16} className="me-2" /> Thiết lập MFA</a></li>
                            <li><hr className="dropdown-divider" /></li>
                            <li><a className="dropdown-item text-danger" href="#"><Icon.Trash2 size={16} className="me-2" /> Xóa</a></li>
                          </ul>
                        </div>
                      </td>
                    </tr>
                    
                    {/* User Row 2 */}
                    <tr>
                      <td>
                        <div className="form-check">
                          <input 
                            className="form-check-input" 
                            type="checkbox" 
                            checked={selectedUsers.includes('2')}
                            onChange={(e) => handleSelectUser('2', e.target.checked)}
                          />
                        </div>
                      </td>
                      <td>
                        <div className="d-flex align-items-center">
                          <div className="user-avatar me-2" style={{ backgroundColor: '#3a86ff' }}>TH</div>
                          <div>
                            <div>Trần Thị Hương</div>
                            <div className="text-muted small">huong.tran@example.com</div>
                          </div>
                        </div>
                      </td>
                      <td>
                        <span className="role-badge manager">Quản lý</span>
                      </td>
                      <td>Nhân sự</td>
                      <td>
                        <span className="user-status active">Đang hoạt động</span>
                      </td>
                      <td>
                        <Icon.CheckCircle className="text-success" size={16} /> WebAuthn
                      </td>
                      <td>3 giờ trước</td>
                      <td>
                        <div className="btn-group">
                          <button 
                            type="button" 
                            className="btn btn-sm btn-outline-secondary" 
                            onClick={() => handleViewUser('2')}
                          >
                            <Icon.Eye size={16} />
                          </button>
                          <button type="button" className="btn btn-sm btn-outline-secondary">
                            <Icon.Edit size={16} />
                          </button>
                          <button type="button" className="btn btn-sm btn-outline-secondary dropdown-toggle dropdown-toggle-split" data-bs-toggle="dropdown" aria-expanded="false">
                            <span className="visually-hidden">Xem thêm</span>
                          </button>
                          <ul className="dropdown-menu dropdown-menu-end">
                            <li><a className="dropdown-item" href="#"><Icon.Shield size={16} className="me-2" /> Quản lý quyền</a></li>
                            <li><a className="dropdown-item" href="#"><Icon.Key size={16} className="me-2" /> Đặt lại mật khẩu</a></li>
                            <li><a className="dropdown-item" href="#"><Icon.Lock size={16} className="me-2" /> Thiết lập MFA</a></li>
                            <li><hr className="dropdown-divider" /></li>
                            <li><a className="dropdown-item text-danger" href="#"><Icon.Trash2 size={16} className="me-2" /> Xóa</a></li>
                          </ul>
                        </div>
                      </td>
                    </tr>
                    
                    {/* Additional users would go here */}
                  </tbody>
                </table>
              </div>

              {/* Pagination */}
              <div className="d-flex justify-content-between align-items-center mt-4">
                <div>
                  <span className="text-muted">Hiển thị 1-5 của 156 người dùng</span>
                </div>
                <nav aria-label="User pagination">
                  <ul className="pagination">
                    <li className="page-item disabled">
                      <a className="page-link" href="#" aria-label="Previous">
                        <span aria-hidden="true">&laquo;</span>
                      </a>
                    </li>
                    <li className="page-item active"><a className="page-link" href="#">1</a></li>
                    <li className="page-item"><a className="page-link" href="#">2</a></li>
                    <li className="page-item"><a className="page-link" href="#">3</a></li>
                    <li className="page-item">
                      <a className="page-link" href="#" aria-label="Next">
                        <span aria-hidden="true">&raquo;</span>
                      </a>
                    </li>
                  </ul>
                </nav>
              </div>
            </div>
          </div>
        </>
      ) : (
        /* User Detail View */
        <div>
          <div className="d-flex justify-content-between align-items-center mb-4">
            <button type="button" className="btn btn-outline-secondary" onClick={handleBackToList}>
              <Icon.ArrowLeft size={16} className="me-2" /> Quay lại danh sách
            </button>
            <div>
              <button type="button" className="btn btn-outline-primary me-2">
                <Icon.Edit size={16} className="me-2" /> Chỉnh sửa
              </button>
              <div className="btn-group">
                <button type="button" className="btn btn-outline-secondary dropdown-toggle" data-bs-toggle="dropdown" aria-expanded="false">
                  <Icon.MoreHorizontal size={16} className="me-2" /> Thao tác
                </button>
                <ul className="dropdown-menu dropdown-menu-end">
                  <li><a className="dropdown-item" href="#"><Icon.Key size={16} className="me-2" /> Đặt lại mật khẩu</a></li>
                  <li><a className="dropdown-item" href="#"><Icon.Shield size={16} className="me-2" /> Quản lý quyền</a></li>
                  <li><a className="dropdown-item" href="#"><Icon.Lock size={16} className="me-2" /> Thiết lập MFA</a></li>
                  <li><hr className="dropdown-divider" /></li>
                  <li><a className="dropdown-item" href="#"><Icon.ToggleRight size={16} className="me-2" /> Kích hoạt người dùng</a></li>
                  <li><a className="dropdown-item" href="#"><Icon.ToggleLeft size={16} className="me-2" /> Vô hiệu hóa người dùng</a></li>
                  <li><a className="dropdown-item" href="#"><Icon.Unlock size={16} className="me-2" /> Mở khóa tài khoản</a></li>
                  <li><hr className="dropdown-divider" /></li>
                  <li><a className="dropdown-item text-danger" href="#"><Icon.Trash2 size={16} className="me-2" /> Xóa người dùng</a></li>
                </ul>
              </div>
            </div>
          </div>

          {/* User Detail Content */}
          <div>
            {/* User Header */}
            <div className="user-detail-header">
              <div className="user-detail-avatar">TH</div>
              <div className="user-detail-info">
                <h2>Trần Thị Hương</h2>
                <div className="d-flex align-items-center">
                  <span className="role-badge manager me-2">Quản lý</span>
                  <span className="user-status active me-3">Đang hoạt động</span>
                  <span className="text-muted">huong.tran@example.com</span>
                </div>
              </div>
            </div>

            {/* User Stats */}
            <div className="row mb-4">
              <div className="col-md-3 mb-3 mb-md-0">
                <div className="user-stat-card">
                  <h4>Đăng nhập cuối</h4>
                  <div className="user-stat-value">3 giờ trước</div>
                </div>
              </div>
              <div className="col-md-3 mb-3 mb-md-0">
                <div className="user-stat-card">
                  <h4>Đăng nhập thất bại</h4>
                  <div className="user-stat-value">0</div>
                </div>
              </div>
              <div className="col-md-3 mb-3 mb-md-0">
                <div className="user-stat-card">
                  <h4>Phiên hiện tại</h4>
                  <div className="user-stat-value">2</div>
                </div>
              </div>
              <div className="col-md-3">
                <div className="user-stat-card">
                  <h4>Tạo tài khoản</h4>
                  <div className="user-stat-value">14/03/2024</div>
                </div>
              </div>
            </div>

            {/* User Detail Tabs */}
            <ul className="nav nav-tabs detail-nav-tabs" role="tablist">
              <li className="nav-item" role="presentation">
                <button 
                  className={`nav-link ${activeDetailTab === 'overview' ? 'active' : ''}`} 
                  onClick={() => setActiveDetailTab('overview')}
                  type="button"
                >
                  Tổng quan
                </button>
              </li>
              <li className="nav-item" role="presentation">
                <button 
                  className={`nav-link ${activeDetailTab === 'activity' ? 'active' : ''}`} 
                  onClick={() => setActiveDetailTab('activity')}
                  type="button"
                >
                  Hoạt động
                </button>
              </li>
              <li className="nav-item" role="presentation">
                <button 
                  className={`nav-link ${activeDetailTab === 'permissions' ? 'active' : ''}`} 
                  onClick={() => setActiveDetailTab('permissions')}
                  type="button"
                >
                  Quyền
                </button>
              </li>
              <li className="nav-item" role="presentation">
                <button 
                  className={`nav-link ${activeDetailTab === 'sessions' ? 'active' : ''}`} 
                  onClick={() => setActiveDetailTab('sessions')}
                  type="button"
                >
                  Phiên & Thiết bị
                </button>
              </li>
              <li className="nav-item" role="presentation">
                <button 
                  className={`nav-link ${activeDetailTab === 'auth' ? 'active' : ''}`} 
                  onClick={() => setActiveDetailTab('auth')}
                  type="button"
                >
                  Xác thực
                </button>
              </li>
            </ul>

            <div className="tab-content">
              {/* Overview Tab */}
              {activeDetailTab === 'overview' && (
                <div className="row">
                  <div className="col-md-6">
                    <div className="iam-card mb-4">
                      <div className="iam-card-header d-flex justify-content-between align-items-center">
                        <h3 className="mb-0">Thông tin cá nhân</h3>
                        <button className="btn btn-sm btn-outline-secondary">
                          <Icon.Edit size={16} />
                        </button>
                      </div>
                      <div className="iam-card-body">
                        <div className="row mb-3">
                          <div className="col-md-4 text-muted">Họ và tên:</div>
                          <div className="col-md-8">Trần Thị Hương</div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-4 text-muted">Email:</div>
                          <div className="col-md-8">huong.tran@example.com</div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-4 text-muted">Vai trò:</div>
                          <div className="col-md-8">Quản lý</div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-4 text-muted">Phòng ban:</div>
                          <div className="col-md-8">Nhân sự</div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-4 text-muted">Chức vụ:</div>
                          <div className="col-md-8">Quản lý nhân sự cấp cao</div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-4 text-muted">Điện thoại:</div>
                          <div className="col-md-8">+84 912 345 678</div>
                        </div>
                        <div className="row">
                          <div className="col-md-4 text-muted">Vị trí:</div>
                          <div className="col-md-8">TP. Hồ Chí Minh</div>
                        </div>
                      </div>
                    </div>
                  </div>
                  <div className="col-md-6">
                    <div className="iam-card mb-4">
                      <div className="iam-card-header">
                        <h3 className="mb-0">Trạng thái tài khoản</h3>
                      </div>
                      <div className="iam-card-body">
                        <div className="row mb-3">
                          <div className="col-md-5 text-muted">Trạng thái:</div>
                          <div className="col-md-7">
                            <span className="user-status active">Đang hoạt động</span>
                          </div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-5 text-muted">Đăng nhập cuối:</div>
                          <div className="col-md-7">Hôm nay, 14:32</div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-5 text-muted">Tạo tài khoản:</div>
                          <div className="col-md-7">14/03/2024, 09:45</div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-5 text-muted">Cập nhật cuối:</div>
                          <div className="col-md-7">Hôm qua, 16:23</div>
                        </div>
                        <div className="row mb-3">
                          <div className="col-md-5 text-muted">Phương thức xác thực:</div>
                          <div className="col-md-7">Mật khẩu + MFA</div>
                        </div>
                        <div className="row">
                          <div className="col-md-5 text-muted">Loại MFA:</div>
                          <div className="col-md-7">
                            <span className="badge bg-primary">WebAuthn</span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              )}

              {/* Other tabs content would go here */}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default UsersPage;