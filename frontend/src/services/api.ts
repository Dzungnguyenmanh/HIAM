import axios, { AxiosInstance, InternalAxiosRequestConfig, AxiosResponse } from 'axios';

// Đọc URL cơ sở từ biến môi trường hoặc sử dụng mặc định
const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

// Tạo một instance axios với cấu hình mặc định
const apiClient: AxiosInstance = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Thêm interceptor request để đính kèm token xác thực
apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem('iam_auth_token');
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Thêm interceptor response để xử lý lỗi xác thực
apiClient.interceptors.response.use(
  (response: AxiosResponse) => response,
  async (error) => {
    const originalRequest = error.config as any;

    // Nếu lỗi 401 (Unauthorized) và chưa thử lại
    if (error.response && error.response.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true;

      try {
        // Thử làm mới token (trong trường hợp thực tế, bạn gọi API refresh token)
        // Đối với mục đích demo, chỉ chuyển hướng đến trang đăng nhập
        window.location.href = '/login';
        return Promise.reject(error);
      } catch (refreshError) {
        // Nếu không thể làm mới token, đăng xuất
        localStorage.removeItem('iam_auth_token');
        localStorage.removeItem('iam_user');
        window.location.href = '/login';
        return Promise.reject(refreshError);
      }
    }

    return Promise.reject(error);
  }
);

// Xuất ra một API client đã được cấu hình
export default apiClient;