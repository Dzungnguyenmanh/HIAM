import apiClient from './api';

// Định nghĩa interface cho Role
export interface Role {
  id: number;
  name: string;
  description?: string;
  created_at: string;
  updated_at: string;
  permissions?: string[];
}

// Định nghĩa interface cho Permission
export interface Permission {
  id: string;
  description: string;
}

// Định nghĩa các tham số cho truy vấn vai trò
export interface RoleQueryParams {
  page?: number;
  limit?: number;
  search?: string;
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

class RoleService {
  /**
   * Lấy danh sách vai trò với các tùy chọn lọc
   */
  async getRoles(params: RoleQueryParams = {}): Promise<PaginatedResult<Role>> {
    try {
      const response = await apiClient.get('/roles', { params });
      return response.data;
    } catch (error) {
      console.error('Failed to fetch roles:', error);
      throw error;
    }
  }

  /**
   * Lấy danh sách tất cả vai trò (không phân trang)
   */
  async getAllRoles(): Promise<Role[]> {
    try {
      const response = await apiClient.get('/roles/all');
      return response.data;
    } catch (error) {
      console.error('Failed to fetch all roles:', error);
      throw error;
    }
  }

  /**
   * Lấy thông tin chi tiết một vai trò
   */
  async getRoleById(id: number): Promise<Role> {
    try {
      const response = await apiClient.get(`/roles/${id}`);
      return response.data;
    } catch (error) {
      console.error(`Failed to fetch role ${id}:`, error);
      throw error;
    }
  }

  /**
   * Tạo vai trò mới
   */
  async createRole(roleData: Partial<Role>): Promise<Role> {
    try {
      const response = await apiClient.post('/roles', roleData);
      return response.data;
    } catch (error) {
      console.error('Failed to create role:', error);
      throw error;
    }
  }

  /**
   * Cập nhật thông tin vai trò
   */
  async updateRole(id: number, roleData: Partial<Role>): Promise<Role> {
    try {
      const response = await apiClient.put(`/roles/${id}`, roleData);
      return response.data;
    } catch (error) {
      console.error(`Failed to update role ${id}:`, error);
      throw error;
    }
  }

  /**
   * Xóa vai trò
   */
  async deleteRole(id: number): Promise<void> {
    try {
      await apiClient.delete(`/roles/${id}`);
    } catch (error) {
      console.error(`Failed to delete role ${id}:`, error);
      throw error;
    }
  }

  /**
   * Lấy danh sách tất cả các quyền
   */
  async getAllPermissions(): Promise<Permission[]> {
    try {
      const response = await apiClient.get('/permissions');
      return response.data;
    } catch (error) {
      console.error('Failed to fetch permissions:', error);
      throw error;
    }
  }

  /**
   * Gán quyền cho vai trò
   */
  async assignPermissionsToRole(roleId: number, permissionIds: string[]): Promise<Role> {
    try {
      const response = await apiClient.post(`/roles/${roleId}/permissions`, { 
        permissions: permissionIds 
      });
      return response.data;
    } catch (error) {
      console.error(`Failed to assign permissions to role ${roleId}:`, error);
      throw error;
    }
  }

  /**
   * Gán vai trò cho người dùng
   */
  async assignRoleToUser(userId: number, roleId: number): Promise<void> {
    try {
      await apiClient.post(`/roles/assign`, { 
        user_id: userId, 
        role_id: roleId 
      });
    } catch (error) {
      console.error(`Failed to assign role ${roleId} to user ${userId}:`, error);
      throw error;
    }
  }

  /**
   * Xóa vai trò khỏi người dùng
   */
  async removeRoleFromUser(userId: number, roleId: number): Promise<void> {
    try {
      await apiClient.delete(`/roles/assign`, { 
        data: { 
          user_id: userId, 
          role_id: roleId 
        } 
      });
    } catch (error) {
      console.error(`Failed to remove role ${roleId} from user ${userId}:`, error);
      throw error;
    }
  }
}

export default new RoleService();