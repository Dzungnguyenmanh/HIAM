import React from 'react';
import * as Icon from 'react-feather';
import { User } from '../../services/userService';

// Định nghĩa các props cho component
interface UserTableProps {
  users: User[];
  loading: boolean;
  error: string | null;
  selectedUsers: number[];
  onViewUser: (userId: number) => void;
  onEditUser: (userId: number) => void;
  onDeleteUser: (userId: number) => void;
  onResetPassword: (userId: number) => void;
  onManageRoles: (userId: number) => void;
  onSetupMfa: (userId: number) => void;
  onSelectUser: (userId: number, selected: boolean) => void;
  onSelectAllUsers: (selected: boolean) => void;
  sortBy: string;
  sortDirection: 'asc' | 'desc';
  onSort: (field: string) => void;
}

// Format date string to locale date time
const formatDate = (dateString: string | null): string => {
  if (!dateString) return 'Chưa đăng nhập';
  
  const date = new Date(dateString);
  const now = new Date();
  const diff = Math.floor((now.getTime() - date.getTime()) / 1000);
  
  if (diff < 60) {
    return 'Vừa xong';
  } else if (diff < 3600) {
    const minutes = Math.floor(diff / 60);
    return `${minutes} phút trước`;
  } else if (diff < 86400) {
    const hours = Math.floor(diff / 3600);
    return `${hours} giờ trước`;
  } else if (diff < 2592000) {
    const days = Math.floor(diff / 86400);
    return `${days} ngày trước`;
  } else {
    return date.toLocaleDateString('vi-VN');
  }
};

// Component hiển thị biểu tượng MFA
const MfaStatus: React.FC<{ enabled: boolean, method?: string }> = ({ enabled, method }) => {
  if (!enabled) {
    return <Icon.XCircle className="text-muted" size={16} />;
  }
  
  return (
    <div className="d-flex align-items-center">
      <Icon.CheckCircle className="text-success" size={16} /> 
      {method && <span className="ms-1">{method}</span>}
    </div>
  );
};

// Component trạng thái người dùng
const UserStatus: React.FC<{ isActive: boolean }> = ({ isActive }) => {
  if (isActive) {
    return <span className="user-status active">Đang hoạt động</span>;
  }
  return <span className="user-status inactive">Không hoạt động</span>;
};

// Component vai trò người dùng
const UserRole: React.FC<{ role: string }> = ({ role }) => {
  let badgeClass = 'role-badge';
  
  switch (role.toLowerCase()) {
    case 'quản trị viên':
    case 'admin':
      badgeClass += ' admin';
      break;
    case 'quản lý':
    case 'manager':
      badgeClass += ' manager';
      break;
    case 'nhân viên':
    case 'staff':
      badgeClass += ' staff';
      break;
    case 'khách':
    case 'guest':
      badgeClass += ' guest';
      break;
    default:
      badgeClass += ' default';
  }
  
  return <span className={badgeClass}>{role}</span>;
};

// Component chính của bảng người dùng
const UserTable: React.FC<UserTableProps> = ({
  users,
  loading,
  error,
  selectedUsers,
  onViewUser,
  onEditUser,
  onDeleteUser,
  onResetPassword,
  onManageRoles,
  onSetupMfa,
  onSelectUser,
  onSelectAllUsers,
  sortBy,
  sortDirection,
  onSort
}) => {
  const handleSortColumn = (field: string) => {
    onSort(field);
  };
  
  // Component tiêu đề cột có thể sắp xếp
  const SortableColumnHeader: React.FC<{ field: string, label: string }> = ({ field, label }) => {
    return (
      <div 
        className="sortable-column"
        onClick={() => handleSortColumn(field)}
      >
        {label}
        {sortBy === field && (
          <span className="sort-icon ms-1">
            {sortDirection === 'asc' ? <Icon.ChevronUp size={16} /> : <Icon.ChevronDown size={16} />}
          </span>
        )}
      </div>
    );
  };
  
  // Render placeholder khi đang tải
  if (loading) {
    return (
      <div className="table-responsive">
        <table className="user-table" id="userTable">
          <thead>
            <tr>
              <th width="40">
                <div className="form-check">
                  <input 
                    className="form-check-input" 
                    type="checkbox" 
                    disabled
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
            {[...Array(5)].map((_, index) => (
              <tr key={index} className="placeholder-glow">
                <td><span className="placeholder col-12"></span></td>
                <td>
                  <div className="d-flex align-items-center">
                    <div className="placeholder rounded-circle me-2" style={{ width: '32px', height: '32px' }}></div>
                    <div>
                      <div className="placeholder col-7 mb-1"></div>
                      <div className="placeholder col-9"></div>
                    </div>
                  </div>
                </td>
                <td><span className="placeholder col-8"></span></td>
                <td><span className="placeholder col-6"></span></td>
                <td><span className="placeholder col-7"></span></td>
                <td><span className="placeholder col-4"></span></td>
                <td><span className="placeholder col-8"></span></td>
                <td><span className="placeholder col-10"></span></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }
  
  // Hiển thị thông báo lỗi
  if (error) {
    return (
      <div className="alert alert-danger">
        <Icon.AlertTriangle size={16} className="me-2" />
        {error}
      </div>
    );
  }
  
  // Hiển thị thông báo nếu không có người dùng
  if (users.length === 0) {
    return (
      <div className="text-center py-5">
        <Icon.Users size={48} className="text-muted mb-3" />
        <h4>Không tìm thấy người dùng</h4>
        <p className="text-muted">Không tìm thấy người dùng phù hợp với tiêu chí tìm kiếm hoặc bộ lọc của bạn.</p>
      </div>
    );
  }
  
  // Render bảng người dùng
  return (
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
                  onChange={(e) => onSelectAllUsers(e.target.checked)}
                  checked={selectedUsers.length === users.length && users.length > 0}
                />
              </div>
            </th>
            <th>
              <SortableColumnHeader field="username" label="Người dùng" />
            </th>
            <th>
              <SortableColumnHeader field="role" label="Vai trò" />
            </th>
            <th>Phòng ban</th>
            <th>
              <SortableColumnHeader field="is_active" label="Trạng thái" />
            </th>
            <th>MFA</th>
            <th>
              <SortableColumnHeader field="last_login" label="Đăng nhập cuối" />
            </th>
            <th width="120">Thao tác</th>
          </tr>
        </thead>
        <tbody>
          {users.map((user) => (
            <tr key={user.id}>
              <td>
                <div className="form-check">
                  <input 
                    className="form-check-input" 
                    type="checkbox" 
                    checked={selectedUsers.includes(user.id)}
                    onChange={(e) => onSelectUser(user.id, e.target.checked)}
                  />
                </div>
              </td>
              <td>
                <div className="d-flex align-items-center">
                  <div className="user-avatar me-2" style={{ backgroundColor: generateAvatarColor(user.email) }}>
                    {getInitials(user.first_name || '', user.last_name || '')}
                  </div>
                  <div>
                    <div>{user.first_name} {user.last_name}</div>
                    <div className="text-muted small">{user.email}</div>
                  </div>
                </div>
              </td>
              <td>
                <UserRole role={user.role || 'Người dùng'} />
              </td>
              <td>{user.department || 'Chưa phân loại'}</td>
              <td>
                <UserStatus isActive={user.is_active} />
              </td>
              <td>
                <MfaStatus enabled={user.mfa_enabled || false} method={user.mfa_method} />
              </td>
              <td>{formatDate(user.last_login)}</td>
              <td>
                <div className="btn-group">
                  <button 
                    type="button" 
                    className="btn btn-sm btn-outline-secondary" 
                    onClick={() => onViewUser(user.id)}
                    title="Xem chi tiết"
                  >
                    <Icon.Eye size={16} />
                  </button>
                  <button 
                    type="button" 
                    className="btn btn-sm btn-outline-secondary"
                    onClick={() => onEditUser(user.id)}
                    title="Chỉnh sửa"
                  >
                    <Icon.Edit size={16} />
                  </button>
                  <button type="button" className="btn btn-sm btn-outline-secondary dropdown-toggle dropdown-toggle-split" data-bs-toggle="dropdown" aria-expanded="false">
                    <span className="visually-hidden">Xem thêm</span>
                  </button>
                  <ul className="dropdown-menu dropdown-menu-end">
                    <li>
                      <button 
                        className="dropdown-item" 
                        onClick={() => onManageRoles(user.id)}
                      >
                        <Icon.Shield size={16} className="me-2" /> Quản lý quyền
                      </button>
                    </li>
                    <li>
                      <button 
                        className="dropdown-item" 
                        onClick={() => onResetPassword(user.id)}
                      >
                        <Icon.Key size={16} className="me-2" /> Đặt lại mật khẩu
                      </button>
                    </li>
                    <li>
                      <button 
                        className="dropdown-item" 
                        onClick={() => onSetupMfa(user.id)}
                      >
                        <Icon.Lock size={16} className="me-2" /> Thiết lập MFA
                      </button>
                    </li>
                    <li><hr className="dropdown-divider" /></li>
                    <li>
                      <button 
                        className="dropdown-item text-danger" 
                        onClick={() => onDeleteUser(user.id)}
                      >
                        <Icon.Trash2 size={16} className="me-2" /> Xóa
                      </button>
                    </li>
                  </ul>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

// Hàm tiện ích để tạo chữ cái đầu
const getInitials = (firstName: string, lastName: string): string => {
  const firstInitial = firstName ? firstName.charAt(0).toUpperCase() : '';
  const lastInitial = lastName ? lastName.charAt(0).toUpperCase() : '';
  
  if (firstInitial && lastInitial) {
    return `${firstInitial}${lastInitial}`;
  } else if (firstInitial) {
    return firstInitial;
  } else if (lastInitial) {
    return lastInitial;
  } else {
    return 'U';
  }
};

// Hàm tạo màu cho avatar dựa trên email
const generateAvatarColor = (email: string): string => {
  const colors = [
    '#4361ee', // blue
    '#3a86ff', // light blue
    '#7209b7', // purple
    '#f72585', // pink
    '#4cc9f0', // cyan
    '#4895ef', // sky blue
    '#560bad', // dark purple
    '#480ca8', // violet
    '#3f37c9', // indigo
    '#4361ee', // royal blue
    '#4cc9f0', // aqua
    '#4895ef', // sky
    '#4cc9f0', // azure
  ];
  
  // Tạo một số dựa trên email để làm chỉ số cho mảng màu
  let hash = 0;
  for (let i = 0; i < email.length; i++) {
    hash = email.charCodeAt(i) + ((hash << 5) - hash);
  }
  
  const index = Math.abs(hash) % colors.length;
  return colors[index];
};

export default UserTable;