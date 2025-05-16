import React, { useState } from 'react';
import * as Icon from 'react-feather';
import './MfaPage.css';

const MfaPage: React.FC = () => {
  const [activeTab, setActiveTab] = useState('methods');
  
  return (
    <div className="mfa-management-container">
      <div className="dashboard-header">
        <div className="row align-items-center">
          <div className="col-md-6">
            <h1>Xác thực đa yếu tố</h1>
            <p className="text-muted">Quản lý cài đặt xác thực đa yếu tố và bảo mật tài khoản</p>
          </div>
          <div className="col-md-6 text-md-end">
            <button type="button" className="btn btn-primary">
              <Icon.Settings size={16} className="me-2" /> Cấu hình MFA toàn hệ thống
            </button>
          </div>
        </div>
      </div>

      <div className="row mb-4">
        <div className="col-lg-3 col-md-6 mb-4">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.Users size={20} />
            </div>
            <div className="stat-card-content">
              <div className="stat-card-value">85%</div>
              <div className="stat-card-label">Người dùng đã bật MFA</div>
            </div>
          </div>
        </div>
        <div className="col-lg-3 col-md-6 mb-4">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.Smartphone size={20} />
            </div>
            <div className="stat-card-content">
              <div className="stat-card-value">123</div>
              <div className="stat-card-label">Thiết bị đã đăng ký</div>
            </div>
          </div>
        </div>
        <div className="col-lg-3 col-md-6 mb-4">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.Shield size={20} />
            </div>
            <div className="stat-card-content">
              <div className="stat-card-value">24</div>
              <div className="stat-card-label">Người dùng cần thiết lập</div>
            </div>
          </div>
        </div>
        <div className="col-lg-3 col-md-6 mb-4">
          <div className="stat-card">
            <div className="stat-card-icon">
              <Icon.AlertTriangle size={20} />
            </div>
            <div className="stat-card-content">
              <div className="stat-card-value">3</div>
              <div className="stat-card-label">Thử thách thất bại</div>
            </div>
          </div>
        </div>
      </div>

      <div className="row mb-4">
        <div className="col-md-12">
          <div className="iam-card">
            <div className="iam-card-header">
              <ul className="nav nav-tabs card-header-tabs">
                <li className="nav-item">
                  <button 
                    className={`nav-link ${activeTab === 'methods' ? 'active' : ''}`}
                    onClick={() => setActiveTab('methods')}
                  >
                    <Icon.Grid className="me-2" size={16} /> Phương thức MFA
                  </button>
                </li>
                <li className="nav-item">
                  <button 
                    className={`nav-link ${activeTab === 'users' ? 'active' : ''}`}
                    onClick={() => setActiveTab('users')}
                  >
                    <Icon.Users className="me-2" size={16} /> Người dùng MFA
                  </button>
                </li>
                <li className="nav-item">
                  <button 
                    className={`nav-link ${activeTab === 'policies' ? 'active' : ''}`}
                    onClick={() => setActiveTab('policies')}
                  >
                    <Icon.Shield className="me-2" size={16} /> Chính sách MFA
                  </button>
                </li>
                <li className="nav-item">
                  <button 
                    className={`nav-link ${activeTab === 'reports' ? 'active' : ''}`}
                    onClick={() => setActiveTab('reports')}
                  >
                    <Icon.BarChart2 className="me-2" size={16} /> Báo cáo
                  </button>
                </li>
              </ul>
            </div>
            <div className="iam-card-body">
              {activeTab === 'methods' && (
                <div className="mfa-methods">
                  <div className="row">
                    <div className="col-lg-6 mb-4">
                      <div className="mfa-method-card active">
                        <div className="mfa-method-card-header">
                          <div className="d-flex align-items-center">
                            <div className="mfa-method-icon">
                              <Icon.Smartphone size={24} />
                            </div>
                            <div>
                              <h3>Ứng dụng xác thực (TOTP)</h3>
                              <span className="badge bg-success">Đang hoạt động</span>
                            </div>
                          </div>
                          <div className="form-check form-switch">
                            <input className="form-check-input" type="checkbox" id="totpToggle" checked onChange={() => {}} />
                          </div>
                        </div>
                        <div className="mfa-method-card-body">
                          <p>
                            Xác thực dựa trên mã một lần (TOTP) với ứng dụng như Google Authenticator, Microsoft Authenticator hoặc Authy.
                          </p>
                          <div className="mfa-method-stats">
                            <div className="d-flex justify-content-between">
                              <span>Người dùng:</span>
                              <span>98</span>
                            </div>
                            <div className="d-flex justify-content-between">
                              <span>Thử thách thành công:</span>
                              <span>99.2%</span>
                            </div>
                          </div>
                          <div className="mt-3">
                            <button className="btn btn-sm btn-outline-primary">
                              <Icon.Settings size={14} className="me-2" /> Cấu hình
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                    
                    <div className="col-lg-6 mb-4">
                      <div className="mfa-method-card active">
                        <div className="mfa-method-card-header">
                          <div className="d-flex align-items-center">
                            <div className="mfa-method-icon">
                              <Icon.Key size={24} />
                            </div>
                            <div>
                              <h3>WebAuthn / FIDO2</h3>
                              <span className="badge bg-success">Đang hoạt động</span>
                            </div>
                          </div>
                          <div className="form-check form-switch">
                            <input className="form-check-input" type="checkbox" id="webauthnToggle" checked onChange={() => {}} />
                          </div>
                        </div>
                        <div className="mfa-method-card-body">
                          <p>
                            Xác thực mạnh với khóa bảo mật vật lý (YubiKey) hoặc xác thực sinh trắc học (Touch ID, Face ID, Windows Hello).
                          </p>
                          <div className="mfa-method-stats">
                            <div className="d-flex justify-content-between">
                              <span>Người dùng:</span>
                              <span>45</span>
                            </div>
                            <div className="d-flex justify-content-between">
                              <span>Thử thách thành công:</span>
                              <span>99.8%</span>
                            </div>
                          </div>
                          <div className="mt-3">
                            <button className="btn btn-sm btn-outline-primary">
                              <Icon.Settings size={14} className="me-2" /> Cấu hình
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                    
                    <div className="col-lg-6 mb-4">
                      <div className="mfa-method-card">
                        <div className="mfa-method-card-header">
                          <div className="d-flex align-items-center">
                            <div className="mfa-method-icon">
                              <Icon.MessageSquare size={24} />
                            </div>
                            <div>
                              <h3>SMS / Tin nhắn văn bản</h3>
                              <span className="badge bg-secondary">Không hoạt động</span>
                            </div>
                          </div>
                          <div className="form-check form-switch">
                            <input className="form-check-input" type="checkbox" id="smsToggle" onChange={() => {}} />
                          </div>
                        </div>
                        <div className="mfa-method-card-body">
                          <p>
                            Gửi mã xác thực một lần qua SMS đến điện thoại của người dùng. Không khuyến nghị vì lý do bảo mật.
                          </p>
                          <div className="mfa-method-stats">
                            <div className="d-flex justify-content-between">
                              <span>Người dùng:</span>
                              <span>0</span>
                            </div>
                            <div className="d-flex justify-content-between">
                              <span>Thử thách thành công:</span>
                              <span>N/A</span>
                            </div>
                          </div>
                          <div className="mt-3">
                            <button className="btn btn-sm btn-outline-primary" disabled>
                              <Icon.Settings size={14} className="me-2" /> Cấu hình
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                    
                    <div className="col-lg-6 mb-4">
                      <div className="mfa-method-card">
                        <div className="mfa-method-card-header">
                          <div className="d-flex align-items-center">
                            <div className="mfa-method-icon">
                              <Icon.Mail size={24} />
                            </div>
                            <div>
                              <h3>Email</h3>
                              <span className="badge bg-secondary">Không hoạt động</span>
                            </div>
                          </div>
                          <div className="form-check form-switch">
                            <input className="form-check-input" type="checkbox" id="emailToggle" onChange={() => {}} />
                          </div>
                        </div>
                        <div className="mfa-method-card-body">
                          <p>
                            Gửi mã xác thực một lần qua email đến địa chỉ email của người dùng. Không khuyến nghị làm phương thức chính.
                          </p>
                          <div className="mfa-method-stats">
                            <div className="d-flex justify-content-between">
                              <span>Người dùng:</span>
                              <span>0</span>
                            </div>
                            <div className="d-flex justify-content-between">
                              <span>Thử thách thành công:</span>
                              <span>N/A</span>
                            </div>
                          </div>
                          <div className="mt-3">
                            <button className="btn btn-sm btn-outline-primary" disabled>
                              <Icon.Settings size={14} className="me-2" /> Cấu hình
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                    
                    <div className="col-lg-6 mb-4">
                      <div className="mfa-method-card active">
                        <div className="mfa-method-card-header">
                          <div className="d-flex align-items-center">
                            <div className="mfa-method-icon">
                              <Icon.Code size={24} />
                            </div>
                            <div>
                              <h3>Mã khôi phục</h3>
                              <span className="badge bg-success">Đang hoạt động</span>
                            </div>
                          </div>
                          <div className="form-check form-switch">
                            <input className="form-check-input" type="checkbox" id="recoveryToggle" checked onChange={() => {}} />
                          </div>
                        </div>
                        <div className="mfa-method-card-body">
                          <p>
                            Mã khôi phục dự phòng một lần dùng cho trường hợp người dùng mất thiết bị chính.
                          </p>
                          <div className="mfa-method-stats">
                            <div className="d-flex justify-content-between">
                              <span>Người dùng:</span>
                              <span>132</span>
                            </div>
                            <div className="d-flex justify-content-between">
                              <span>Sử dụng:</span>
                              <span>7 lần</span>
                            </div>
                          </div>
                          <div className="mt-3">
                            <button className="btn btn-sm btn-outline-primary">
                              <Icon.Settings size={14} className="me-2" /> Cấu hình
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                    
                    <div className="col-lg-6 mb-4">
                      <div className="mfa-method-card add-method-card">
                        <div className="text-center py-5">
                          <Icon.PlusCircle size={48} className="mb-3" />
                          <h3>Thêm phương thức mới</h3>
                          <p className="text-muted">Cấu hình một phương thức xác thực mới</p>
                          <button className="btn btn-primary mt-2">
                            <Icon.Plus size={16} className="me-2" /> Thêm phương thức
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              )}
              
              {activeTab === 'users' && (
                <div className="mfa-users">
                  <div className="table-responsive">
                    <table className="table table-hover">
                      <thead>
                        <tr>
                          <th>Người dùng</th>
                          <th>Vai trò</th>
                          <th>Trạng thái MFA</th>
                          <th>Phương thức</th>
                          <th>Thiết lập lần cuối</th>
                          <th>Thao tác</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr>
                          <td>
                            <div className="d-flex align-items-center">
                              <div className="user-avatar me-2" style={{ backgroundColor: '#4361ee' }}>NA</div>
                              <div>Nguyễn Văn An</div>
                            </div>
                          </td>
                          <td><span className="role-badge admin">Quản trị viên</span></td>
                          <td><span className="badge bg-success">Đã bật</span></td>
                          <td>TOTP, WebAuthn</td>
                          <td>14/05/2024</td>
                          <td>
                            <button className="btn btn-sm btn-outline-secondary me-2">
                              <Icon.Eye size={14} /> Xem
                            </button>
                            <button className="btn btn-sm btn-outline-primary">
                              <Icon.Edit size={14} /> Sửa
                            </button>
                          </td>
                        </tr>
                        <tr>
                          <td>
                            <div className="d-flex align-items-center">
                              <div className="user-avatar me-2" style={{ backgroundColor: '#3a86ff' }}>TH</div>
                              <div>Trần Thị Hương</div>
                            </div>
                          </td>
                          <td><span className="role-badge manager">Quản lý</span></td>
                          <td><span className="badge bg-success">Đã bật</span></td>
                          <td>WebAuthn</td>
                          <td>10/05/2024</td>
                          <td>
                            <button className="btn btn-sm btn-outline-secondary me-2">
                              <Icon.Eye size={14} /> Xem
                            </button>
                            <button className="btn btn-sm btn-outline-primary">
                              <Icon.Edit size={14} /> Sửa
                            </button>
                          </td>
                        </tr>
                        <tr>
                          <td>
                            <div className="d-flex align-items-center">
                              <div className="user-avatar me-2" style={{ backgroundColor: '#4cc9f0' }}>ĐM</div>
                              <div>Đỗ Minh Quân</div>
                            </div>
                          </td>
                          <td><span className="role-badge user">Người dùng</span></td>
                          <td><span className="badge bg-danger">Chưa bật</span></td>
                          <td>Không có</td>
                          <td>N/A</td>
                          <td>
                            <button className="btn btn-sm btn-primary">
                              <Icon.Shield size={14} /> Bắt buộc MFA
                            </button>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </div>
              )}
              
              {activeTab === 'policies' && (
                <div className="mfa-policies">
                  <div className="iam-card mb-4">
                    <div className="iam-card-header d-flex justify-content-between align-items-center">
                      <h3>Chính sách MFA toàn hệ thống</h3>
                      <button className="btn btn-sm btn-outline-primary">
                        <Icon.Edit size={14} className="me-2" /> Chỉnh sửa
                      </button>
                    </div>
                    <div className="iam-card-body">
                      <div className="row mb-3">
                        <div className="col-md-4">Trạng thái:</div>
                        <div className="col-md-8">
                          <span className="badge bg-success">Đang hoạt động</span>
                        </div>
                      </div>
                      <div className="row mb-3">
                        <div className="col-md-4">Yêu cầu MFA cho tất cả người dùng:</div>
                        <div className="col-md-8">
                          <span className="badge bg-warning">Chỉ người dùng mới</span>
                        </div>
                      </div>
                      <div className="row mb-3">
                        <div className="col-md-4">Bắt buộc đối với:</div>
                        <div className="col-md-8">
                          <span className="role-badge admin me-1">Quản trị viên</span>
                          <span className="role-badge manager me-1">Quản lý</span>
                        </div>
                      </div>
                      <div className="row mb-3">
                        <div className="col-md-4">Phương thức MFA cho phép:</div>
                        <div className="col-md-8">
                          <span className="badge bg-secondary me-1">TOTP</span>
                          <span className="badge bg-secondary me-1">WebAuthn</span>
                          <span className="badge bg-secondary me-1">Mã khôi phục</span>
                        </div>
                      </div>
                      <div className="row">
                        <div className="col-md-4">Thực thi khi:</div>
                        <div className="col-md-8">
                          <ul className="mb-0">
                            <li>Đăng nhập từ thiết bị mới</li>
                            <li>Đăng nhập từ IP không xác định</li>
                            <li>Thay đổi mật khẩu</li>
                            <li>Thực hiện thao tác nhạy cảm</li>
                          </ul>
                        </div>
                      </div>
                    </div>
                  </div>

                  <div className="iam-card">
                    <div className="iam-card-header d-flex justify-content-between align-items-center">
                      <h3>Cấu hình nâng cao</h3>
                      <button className="btn btn-sm btn-outline-primary">
                        <Icon.Settings size={14} className="me-2" /> Cấu hình
                      </button>
                    </div>
                    <div className="iam-card-body">
                      <div className="mb-3">
                        <div className="d-flex justify-content-between mb-2">
                          <label className="form-label">Thời gian chờ xác thực (giây)</label>
                          <span>60</span>
                        </div>
                        <input type="range" className="form-range" min="30" max="300" step="10" id="timeoutRange" defaultValue="60" disabled />
                      </div>
                      <div className="mb-3">
                        <div className="d-flex justify-content-between mb-2">
                          <label className="form-label">Số lần thử lại tối đa</label>
                          <span>3</span>
                        </div>
                        <input type="range" className="form-range" min="1" max="10" step="1" id="retriesRange" defaultValue="3" disabled />
                      </div>
                      <div className="mb-3">
                        <div className="d-flex justify-content-between mb-2">
                          <label className="form-label">Thời gian khóa tài khoản sau thất bại (phút)</label>
                          <span>15</span>
                        </div>
                        <input type="range" className="form-range" min="5" max="60" step="5" id="lockoutRange" defaultValue="15" disabled />
                      </div>
                      <div className="mb-3">
                        <div className="form-check form-switch">
                          <input className="form-check-input" type="checkbox" id="rememberMfaToggle" checked disabled />
                          <label className="form-check-label" htmlFor="rememberMfaToggle">
                            Cho phép "Ghi nhớ thiết bị này" (30 ngày)
                          </label>
                        </div>
                      </div>
                      <div className="mb-3">
                        <div className="form-check form-switch">
                          <input className="form-check-input" type="checkbox" id="contextMfaToggle" checked disabled />
                          <label className="form-check-label" htmlFor="contextMfaToggle">
                            Xác thực thích ứng theo ngữ cảnh
                          </label>
                        </div>
                      </div>
                      <div className="mb-3">
                        <div className="form-check form-switch">
                          <input className="form-check-input" type="checkbox" id="notifyMfaToggle" checked disabled />
                          <label className="form-check-label" htmlFor="notifyMfaToggle">
                            Thông báo thử thách MFA bất thường
                          </label>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              )}
              
              {activeTab === 'reports' && (
                <div className="mfa-reports">
                  <div className="alert alert-info">
                    <Icon.Info className="me-2" />
                    Báo cáo chi tiết về MFA đang được phát triển. Chức năng này sẽ có sẵn trong bản cập nhật tiếp theo.
                  </div>
                  <div className="placeholder-box text-center py-5">
                    <Icon.BarChart2 size={64} className="mb-3" />
                    <h3>Báo cáo MFA</h3>
                    <p>Các số liệu thống kê và báo cáo về việc sử dụng MFA sẽ được hiển thị ở đây.</p>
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

export default MfaPage;