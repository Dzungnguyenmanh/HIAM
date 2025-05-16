import apiClient from './api';

interface LoginCredentials {
  username: string;
  password: string;
}

interface LoginResponse {
  token: string;
  user: {
    id: number;
    username: string;
    email: string;
    role: string;
    permissions: string[];
  };
}

interface MfaVerifyRequest {
  code: string;
  mfaToken: string;
}

interface MfaVerifyResponse {
  token: string;
}

class AuthService {
  /**
   * Đăng nhập người dùng
   */
  async login(credentials: LoginCredentials): Promise<LoginResponse> {
    try {
      const response = await apiClient.post<LoginResponse>('/auth/login', credentials);
      return response.data;
    } catch (error) {
      console.error('Login failed:', error);
      throw error;
    }
  }

  /**
   * Đăng xuất người dùng
   */
  async logout(): Promise<void> {
    try {
      await apiClient.post('/auth/logout');
      localStorage.removeItem('iam_auth_token');
      localStorage.removeItem('iam_user');
    } catch (error) {
      console.error('Logout failed:', error);
      // Xóa token ngay cả khi API bị lỗi
      localStorage.removeItem('iam_auth_token');
      localStorage.removeItem('iam_user');
      throw error;
    }
  }

  /**
   * Xác minh mã MFA
   */
  async verifyMfa(verifyRequest: MfaVerifyRequest): Promise<MfaVerifyResponse> {
    try {
      const response = await apiClient.post<MfaVerifyResponse>('/auth/mfa/verify', verifyRequest);
      return response.data;
    } catch (error) {
      console.error('MFA verification failed:', error);
      throw error;
    }
  }

  /**
   * Kiểm tra xem người dùng có đang đăng nhập không
   */
  isAuthenticated(): boolean {
    return !!localStorage.getItem('iam_auth_token');
  }

  /**
   * Lấy token xác thực hiện tại
   */
  getToken(): string | null {
    return localStorage.getItem('iam_auth_token');
  }

  /**
   * Lấy thông tin người dùng hiện tại
   */
  getCurrentUser(): any {
    const userStr = localStorage.getItem('iam_user');
    if (userStr) {
      return JSON.parse(userStr);
    }
    return null;
  }

  /**
   * Làm mới token (trong trường hợp thực, bạn sẽ gọi API refresh token)
   */
  async refreshToken(): Promise<string> {
    try {
      const response = await apiClient.post<{token: string}>('/auth/refresh');
      const { token } = response.data;
      localStorage.setItem('iam_auth_token', token);
      return token;
    } catch (error) {
      console.error('Token refresh failed:', error);
      throw error;
    }
  }
}

export default new AuthService();