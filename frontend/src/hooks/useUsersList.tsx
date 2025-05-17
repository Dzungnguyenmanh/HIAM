import { useState, useEffect, useCallback } from 'react';
import userService, { User, UserQueryParams, PaginatedResult } from '../services/userService';

interface UseUsersListReturn {
  users: User[];
  selectedUsers: number[];
  loading: boolean;
  error: string | null;
  totalUsers: number;
  totalPages: number;
  currentPage: number;
  itemsPerPage: number;
  searchQuery: string;
  roleFilter: string | number | null;
  statusFilter: string | null;
  mfaFilter: string | null;
  departmentFilter: string | null;
  locationFilter: string | null;
  sortBy: string;
  sortDirection: 'asc' | 'desc';
  handleSearchChange: (query: string) => void;
  handleFilter: (filterType: string, value: string | number | null) => void;
  handleSort: (field: string) => void;
  handlePageChange: (page: number) => void;
  handleItemsPerPageChange: (itemsPerPage: number) => void;
  selectUser: (userId: number, selected: boolean) => void;
  selectAllUsers: (selected: boolean) => void;
  clearSelectedUsers: () => void;
  refreshUsers: () => Promise<void>;
  bulkActivateUsers: () => Promise<void>;
  bulkDeactivateUsers: () => Promise<void>;
  bulkDeleteUsers: () => Promise<void>;
}

const useUsersList = (): UseUsersListReturn => {
  // Lưu trữ danh sách người dùng và trạng thái loading
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);
  
  // Thông tin phân trang
  const [totalUsers, setTotalUsers] = useState<number>(0);
  const [totalPages, setTotalPages] = useState<number>(0);
  const [currentPage, setCurrentPage] = useState<number>(1);
  const [itemsPerPage, setItemsPerPage] = useState<number>(10);
  
  // Bộ lọc và tìm kiếm
  const [searchQuery, setSearchQuery] = useState<string>('');
  const [roleFilter, setRoleFilter] = useState<string | number | null>(null);
  const [statusFilter, setStatusFilter] = useState<string | null>(null);
  const [mfaFilter, setMfaFilter] = useState<string | null>(null);
  const [departmentFilter, setDepartmentFilter] = useState<string | null>(null);
  const [locationFilter, setLocationFilter] = useState<string | null>(null);
  
  // Sắp xếp
  const [sortBy, setSortBy] = useState<string>('updated_at');
  const [sortDirection, setSortDirection] = useState<'asc' | 'desc'>('desc');
  
  // Quản lý người dùng được chọn
  const [selectedUsers, setSelectedUsers] = useState<number[]>([]);
  
  // Cập nhật danh sách người dùng khi các tham số thay đổi
  const fetchUsers = useCallback(async () => {
    setLoading(true);
    setError(null);
    
    try {
      // Tạo tham số truy vấn
      const params: UserQueryParams = {
        page: currentPage,
        limit: itemsPerPage,
        sort_by: sortBy,
        sort_dir: sortDirection
      };
      
      // Thêm các bộ lọc nếu có
      if (searchQuery) params.search = searchQuery;
      if (roleFilter) params.role_id = roleFilter;
      if (statusFilter) params.is_active = statusFilter === 'active';
      
      // Gọi service để lấy danh sách người dùng
      const result: PaginatedResult<User> = await userService.getUsers(params);
      
      // Cập nhật state
      setUsers(result.items);
      setTotalUsers(result.total);
      setTotalPages(result.total_pages);
      
      // Đảm bảo các người dùng đã bị xóa không còn trong danh sách đã chọn
      const validSelectedUsers = selectedUsers.filter(id => 
        result.items.some(user => user.id === id)
      );
      
      if (validSelectedUsers.length !== selectedUsers.length) {
        setSelectedUsers(validSelectedUsers);
      }
      
    } catch (err: any) {
      setError(err.message || 'Không thể tải danh sách người dùng');
      
      // Trong trường hợp API chưa sẵn sàng, sử dụng dữ liệu mẫu cho môi trường phát triển
      if (process.env.NODE_ENV === 'development') {
        const mockUsers: User[] = [
          {
            id: 1,
            username: 'admin.user',
            email: 'admin@example.com',
            first_name: 'Nguyễn',
            last_name: 'Văn An',
            role_id: 1,
            role: 'Quản trị viên',
            is_active: true,
            is_verified: true,
            created_at: '2023-05-01T00:00:00.000Z',
            updated_at: '2023-05-01T00:00:00.000Z',
            last_login: '2023-05-16T15:30:00.000Z'
          },
          {
            id: 2,
            username: 'manager.user',
            email: 'huong.tran@example.com',
            first_name: 'Trần',
            last_name: 'Thị Hương',
            role_id: 2,
            role: 'Quản lý',
            is_active: true,
            is_verified: true,
            created_at: '2023-05-02T00:00:00.000Z',
            updated_at: '2023-05-02T00:00:00.000Z',
            last_login: '2023-05-16T12:45:00.000Z'
          },
          {
            id: 3,
            username: 'staff.user',
            email: 'binh.le@example.com',
            first_name: 'Lê',
            last_name: 'Văn Bình',
            role_id: 3,
            role: 'Nhân viên',
            is_active: true,
            is_verified: true,
            created_at: '2023-05-03T00:00:00.000Z',
            updated_at: '2023-05-03T00:00:00.000Z',
            last_login: '2023-05-15T17:20:00.000Z'
          },
          {
            id: 4,
            username: 'guest.user',
            email: 'minh.pham@example.com',
            first_name: 'Phạm',
            last_name: 'Minh',
            role_id: 4,
            role: 'Khách',
            is_active: false,
            is_verified: true,
            created_at: '2023-05-04T00:00:00.000Z',
            updated_at: '2023-05-04T00:00:00.000Z',
            last_login: '2023-05-10T09:15:00.000Z'
          },
          {
            id: 5,
            username: 'inactive.user',
            email: 'mai.nguyen@example.com',
            first_name: 'Nguyễn',
            last_name: 'Thị Mai',
            role_id: 3,
            role: 'Nhân viên',
            is_active: false,
            is_verified: false,
            created_at: '2023-05-05T00:00:00.000Z',
            updated_at: '2023-05-05T00:00:00.000Z',
            last_login: null
          }
        ];
        
        setUsers(mockUsers);
        setTotalUsers(mockUsers.length);
        setTotalPages(1);
      }
    } finally {
      setLoading(false);
    }
  }, [
    currentPage, 
    itemsPerPage, 
    searchQuery, 
    roleFilter, 
    statusFilter, 
    sortBy, 
    sortDirection, 
    selectedUsers
  ]);
  
  // Gọi API khi component được mount hoặc các dependency thay đổi
  useEffect(() => {
    fetchUsers();
  }, [fetchUsers]);
  
  // Hàm xử lý thay đổi tìm kiếm
  const handleSearchChange = (query: string) => {
    setSearchQuery(query);
    setCurrentPage(1); // Reset trang khi thay đổi bộ lọc
  };
  
  // Hàm xử lý thay đổi bộ lọc
  const handleFilter = (filterType: string, value: string | number | null) => {
    switch (filterType) {
      case 'role':
        setRoleFilter(value);
        break;
      case 'status':
        setStatusFilter(value as string);
        break;
      case 'mfa':
        setMfaFilter(value as string);
        break;
      case 'department':
        setDepartmentFilter(value as string);
        break;
      case 'location':
        setLocationFilter(value as string);
        break;
      default:
        return;
    }
    setCurrentPage(1); // Reset trang khi thay đổi bộ lọc
  };
  
  // Hàm xử lý sắp xếp
  const handleSort = (field: string) => {
    if (sortBy === field) {
      // Đảo ngược hướng sắp xếp nếu đã chọn cùng một trường
      setSortDirection(sortDirection === 'asc' ? 'desc' : 'asc');
    } else {
      // Mặc định sắp xếp giảm dần khi chọn trường mới
      setSortBy(field);
      setSortDirection('desc');
    }
  };
  
  // Hàm xử lý thay đổi trang
  const handlePageChange = (page: number) => {
    setCurrentPage(page);
  };
  
  // Hàm xử lý thay đổi số mục trên mỗi trang
  const handleItemsPerPageChange = (perPage: number) => {
    setItemsPerPage(perPage);
    setCurrentPage(1); // Reset về trang đầu tiên
  };
  
  // Hàm chọn người dùng
  const selectUser = (userId: number, selected: boolean) => {
    if (selected) {
      setSelectedUsers([...selectedUsers, userId]);
    } else {
      setSelectedUsers(selectedUsers.filter(id => id !== userId));
    }
  };
  
  // Hàm chọn tất cả người dùng
  const selectAllUsers = (selected: boolean) => {
    if (selected) {
      const allUserIds = users.map(user => user.id);
      setSelectedUsers(allUserIds);
    } else {
      setSelectedUsers([]);
    }
  };
  
  // Hàm xóa tất cả lựa chọn
  const clearSelectedUsers = () => {
    setSelectedUsers([]);
  };
  
  // Hàm làm mới danh sách người dùng
  const refreshUsers = async () => {
    await fetchUsers();
  };
  
  // Hàm kích hoạt hàng loạt người dùng
  const bulkActivateUsers = async () => {
    try {
      setLoading(true);
      for (const userId of selectedUsers) {
        await userService.updateUserStatus(userId, true);
      }
      await fetchUsers();
      setSelectedUsers([]);
    } catch (err: any) {
      setError(err.message || 'Không thể kích hoạt người dùng');
    } finally {
      setLoading(false);
    }
  };
  
  // Hàm vô hiệu hóa hàng loạt người dùng
  const bulkDeactivateUsers = async () => {
    try {
      setLoading(true);
      for (const userId of selectedUsers) {
        await userService.updateUserStatus(userId, false);
      }
      await fetchUsers();
      setSelectedUsers([]);
    } catch (err: any) {
      setError(err.message || 'Không thể vô hiệu hóa người dùng');
    } finally {
      setLoading(false);
    }
  };
  
  // Hàm xóa hàng loạt người dùng
  const bulkDeleteUsers = async () => {
    try {
      setLoading(true);
      for (const userId of selectedUsers) {
        await userService.deleteUser(userId);
      }
      await fetchUsers();
      setSelectedUsers([]);
    } catch (err: any) {
      setError(err.message || 'Không thể xóa người dùng');
    } finally {
      setLoading(false);
    }
  };
  
  return {
    users,
    selectedUsers,
    loading,
    error,
    totalUsers,
    totalPages,
    currentPage,
    itemsPerPage,
    searchQuery,
    roleFilter,
    statusFilter,
    mfaFilter,
    departmentFilter,
    locationFilter,
    sortBy,
    sortDirection,
    handleSearchChange,
    handleFilter,
    handleSort,
    handlePageChange,
    handleItemsPerPageChange,
    selectUser,
    selectAllUsers,
    clearSelectedUsers,
    refreshUsers,
    bulkActivateUsers,
    bulkDeactivateUsers,
    bulkDeleteUsers
  };
};

export default useUsersList;