import React, { createContext, useState, useEffect, useContext } from 'react';

// Định nghĩa kiểu dữ liệu người dùng
interface User {
  id: number;
  username: string;
  email: string;
  role: string;
  permissions: string[];
  last_login?: string;
}

// Định nghĩa kiểu dữ liệu xác thực
interface AuthContextType {
  isAuthenticated: boolean;
  user: User | null;
  token: string | null;
  loading: boolean;
  login: (username: string, password: string) => Promise<void>;
  logout: () => void;
  updateUser: (user: User) => void;
}

// Tạo context với giá trị mặc định
const AuthContext = createContext<AuthContextType>({
  isAuthenticated: false,
  user: null,
  token: null,
  loading: true,
  login: async () => {},
  logout: () => {},
  updateUser: () => {},
});

// Token storage
const TOKEN_KEY = 'iam_auth_token';
const USER_KEY = 'iam_user';

interface AuthProviderProps {
  children: React.ReactNode;
}

export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
  const [isAuthenticated, setIsAuthenticated] = useState<boolean>(false);
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [loading, setLoading] = useState<boolean>(true);

  // Kiểm tra xác thực khi component được tải
  useEffect(() => {
    // Thử lấy token và thông tin người dùng từ localStorage
    const storedToken = localStorage.getItem(TOKEN_KEY);
    const storedUser = localStorage.getItem(USER_KEY);

    if (storedToken && storedUser) {
      setToken(storedToken);
      setUser(JSON.parse(storedUser));
      setIsAuthenticated(true);
    }

    setLoading(false);
  }, []);

  // Hàm đăng nhập
  const login = async (username: string, password: string) => {
    try {
      setLoading(true);
      
      // Trong môi trường thực tế, bạn sẽ gọi API tại đây
      // Mock data cho demo
      const mockUser: User = {
        id: 1,
        username: username,
        email: `${username}@example.com`,
        role: 'admin',
        permissions: ['user:read', 'user:write', 'role:read', 'role:write'],
        last_login: new Date().toISOString()
      };
      
      const mockToken = 'mock_jwt_token_' + Math.random().toString(36).substring(2, 15);
      
      // Lưu thông tin xác thực vào localStorage
      localStorage.setItem(TOKEN_KEY, mockToken);
      localStorage.setItem(USER_KEY, JSON.stringify(mockUser));
      
      // Cập nhật state
      setUser(mockUser);
      setToken(mockToken);
      setIsAuthenticated(true);
      
    } catch (error) {
      console.error('Login failed:', error);
      throw error;
    } finally {
      setLoading(false);
    }
  };

  // Hàm đăng xuất
  const logout = () => {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
    setUser(null);
    setToken(null);
    setIsAuthenticated(false);
  };

  // Hàm cập nhật thông tin người dùng
  const updateUser = (updatedUser: User) => {
    setUser(updatedUser);
    localStorage.setItem(USER_KEY, JSON.stringify(updatedUser));
  };

  // Cung cấp context
  return (
    <AuthContext.Provider value={{
      isAuthenticated,
      user,
      token,
      loading,
      login,
      logout,
      updateUser
    }}>
      {children}
    </AuthContext.Provider>
  );
};

// Hook để sử dụng AuthContext
export const useAuth = () => useContext(AuthContext);

export default AuthContext;