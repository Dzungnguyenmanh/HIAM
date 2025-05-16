import { useState, useEffect, useCallback } from 'react';
import userService, { User, UserQueryParams, PaginatedResult } from '../services/userService';

/**
 * Hook tùy chỉnh để quản lý danh sách người dùng
 */
export const useUsers = (initialParams: UserQueryParams = {}) => {
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<Error | null>(null);
  const [pagination, setPagination] = useState<{
    total: number;
    page: number;
    limit: number;
    totalPages: number;
  }>({
    total: 0,
    page: initialParams.page || 1,
    limit: initialParams.limit || 10,
    totalPages: 0,
  });
  const [queryParams, setQueryParams] = useState<UserQueryParams>(initialParams);

  // Tải danh sách người dùng
  const fetchUsers = useCallback(async (params: UserQueryParams = queryParams) => {
    try {
      setLoading(true);
      setError(null);
      
      const result: PaginatedResult<User> = await userService.getUsers(params);
      
      setUsers(result.items);
      setPagination({
        total: result.total,
        page: result.page,
        limit: result.limit,
        totalPages: result.total_pages,
      });
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to fetch users'));
      console.error('Error fetching users:', err);
    } finally {
      setLoading(false);
    }
  }, [queryParams]);

  // Tải danh sách người dùng khi tham số thay đổi
  useEffect(() => {
    fetchUsers();
  }, [fetchUsers]);

  // Thay đổi tham số truy vấn
  const updateQueryParams = useCallback((newParams: Partial<UserQueryParams>) => {
    setQueryParams(prevParams => {
      // Nếu thay đổi trang hoặc kích thước trang, reset lại trang về 1
      const updatedParams = { 
        ...prevParams, 
        ...newParams,
        page: newParams.page || (newParams.limit && newParams.limit !== prevParams.limit) ? 1 : prevParams.page,
      };
      fetchUsers(updatedParams);
      return updatedParams;
    });
  }, [fetchUsers]);

  // Chuyển trang
  const changePage = useCallback((page: number) => {
    updateQueryParams({ page });
  }, [updateQueryParams]);

  // Thay đổi kích thước trang
  const changeLimit = useCallback((limit: number) => {
    updateQueryParams({ limit, page: 1 });
  }, [updateQueryParams]);

  // Thêm người dùng mới
  const addUser = useCallback(async (userData: Partial<User>) => {
    try {
      setLoading(true);
      await userService.createUser(userData);
      fetchUsers();
      return true;
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to add user'));
      console.error('Error adding user:', err);
      return false;
    } finally {
      setLoading(false);
    }
  }, [fetchUsers]);

  // Cập nhật người dùng
  const updateUser = useCallback(async (id: number, userData: Partial<User>) => {
    try {
      setLoading(true);
      await userService.updateUser(id, userData);
      fetchUsers();
      return true;
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to update user'));
      console.error('Error updating user:', err);
      return false;
    } finally {
      setLoading(false);
    }
  }, [fetchUsers]);

  // Xóa người dùng
  const deleteUser = useCallback(async (id: number) => {
    try {
      setLoading(true);
      await userService.deleteUser(id);
      fetchUsers();
      return true;
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Failed to delete user'));
      console.error('Error deleting user:', err);
      return false;
    } finally {
      setLoading(false);
    }
  }, [fetchUsers]);

  return {
    users,
    loading,
    error,
    pagination,
    queryParams,
    updateQueryParams,
    changePage,
    changeLimit,
    fetchUsers,
    addUser,
    updateUser,
    deleteUser,
  };
};

export default useUsers;