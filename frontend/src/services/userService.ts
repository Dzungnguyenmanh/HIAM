import apiClient from './api';

// Định nghĩa interface cho User
export interface User {
  id: number;
  username: string;
  email: string;
  first_name?: string;
  last_name?: string;
  role_id?: number;
  role?: string;
  is_active: boolean;
  is_verified: boolean;
  created_at: string;
  updated_at: string;
  last_login?: string;
}

// Định nghĩa các tham số cho truy vấn người dùng
export interface UserQueryParams {
  page?: number;
  limit?: number;
  search?: string;
  role_id?: number;
  is_active?: boolean;
  is_verified?: boolean;
  sort_by?: string;
  sort_dir?: 'asc' | 'desc';
}

// Interface cho kết quả phân trang
export interface PaginatedResult<T> {
  items: T[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}

class UserService {
  /**
   * Lấy danh sách người dùng với các tùy chọn lọc
   */
  async getUsers(params: UserQueryParams = {}): Promise<PaginatedResult<User>> {
    try {
      const response = await apiClient.get('/users', { params });
      return response.data;
    } catch (error) {
      console.error('Failed to fetch users:', error);
      throw error;
    }
  }

  /**
   * Lấy thông tin chi tiết một người dùng
   */
  async getUserById(id: number): Promise<User> {
    try {
      const response = await apiClient.get(`/users/${id}`);
      return response.data;
    } catch (error) {
      console.error(`Failed to fetch user ${id}:`, error);
      throw error;
    }
  }

  /**
   * Tạo người dùng mới
   */
  async createUser(userData: Partial<User>): Promise<User> {
    try {
      const response = await apiClient.post('/users', userData);
      return response.data;
    } catch (error) {
      console.error('Failed to create user:', error);
      throw error;
    }
  }

  /**
   * Cập nhật thông tin người dùng
   */
  async updateUser(id: number, userData: Partial<User>): Promise<User> {
    try {
      const response = await apiClient.put(`/users/${id}`, userData);
      return response.data;
    } catch (error) {
      console.error(`Failed to update user ${id}:`, error);
      throw error;
    }
  }

  /**
   * Xóa người dùng
   */
  async deleteUser(id: number): Promise<void> {
    try {
      await apiClient.delete(`/users/${id}`);
    } catch (error) {
      console.error(`Failed to delete user ${id}:`, error);
      throw error;
    }
  }

  /**
   * Cập nhật trạng thái kích hoạt của người dùng
   */
  async updateUserStatus(id: number, isActive: boolean): Promise<User> {
    try {
      const response = await apiClient.patch(`/users/${id}/status`, { is_active: isActive });
      return response.data;
    } catch (error) {
      console.error(`Failed to update user ${id} status:`, error);
      throw error;
    }
  }

  /**
   * Đặt lại mật khẩu cho người dùng
   */
  async resetUserPassword(id: number): Promise<{ password: string }> {
    try {
      const response = await apiClient.post(`/users/${id}/reset-password`);
      return response.data;
    } catch (error) {
      console.error(`Failed to reset password for user ${id}:`, error);
      throw error;
    }
  }

  /**
   * Thay đổi mật khẩu người dùng
   */
  async changePassword(id: number, oldPassword: string, newPassword: string): Promise<void> {
    try {
      await apiClient.post(`/users/${id}/change-password`, {
        old_password: oldPassword,
        new_password: newPassword,
      });
    } catch (error) {
      console.error(`Failed to change password for user ${id}:`, error);
      throw error;
    }
  }

  /**
   * Nhập người dùng từ file CSV
   */
  async importUsers(file: File): Promise<{ imported: number; errors: any[] }> {
    try {
      const formData = new FormData();
      formData.append('file', file);
      
      const response = await apiClient.post('/users/import', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      });
      
      return response.data;
    } catch (error) {
      console.error('Failed to import users:', error);
      throw error;
    }
  }

  /**
   * Xuất danh sách người dùng ra file CSV
   */
  async exportUsers(params: UserQueryParams = {}): Promise<Blob> {
    try {
      const response = await apiClient.get('/users/export', {
        params,
        responseType: 'blob',
      });
      
      return response.data;
    } catch (error) {
      console.error('Failed to export users:', error);
      throw error;
    }
  }
}

export default new UserService();