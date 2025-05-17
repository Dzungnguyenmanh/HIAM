import { useState, useEffect } from 'react';
import axios from 'axios';
import api from '../services/api';

// Định nghĩa kiểu dữ liệu cho thống kê dashboard
export interface DashboardStats {
  userCount: number;
  roleCount: number;
  mfaPercentage: number;
  recentActivitiesCount: number;
  systemStatus: {
    apiServer: 'up' | 'down' | 'degraded';
    database: 'up' | 'down' | 'degraded';
    redisCache: 'up' | 'down' | 'degraded';
    ldapConnector: 'up' | 'down' | 'degraded';
    oauthProvider: 'up' | 'down' | 'degraded';
  };
  isLoading: boolean;
  error: string | null;
}

// Định nghĩa kiểu dữ liệu cho hoạt động gần đây
export interface RecentActivity {
  id: string;
  type: 'user_added' | 'role_changed' | 'mfa_setup' | 'security_alert' | 'settings_updated' | 'login_attempt';
  description: string;
  timestamp: string;
  icon: string;
}

/**
 * Hook tùy chỉnh để lấy thống kê dashboard
 */
export const useDashboardStats = () => {
  const [stats, setStats] = useState<DashboardStats>({
    userCount: 0,
    roleCount: 0,
    mfaPercentage: 0,
    recentActivitiesCount: 0,
    systemStatus: {
      apiServer: 'up',
      database: 'up',
      redisCache: 'up',
      ldapConnector: 'up',
      oauthProvider: 'up'
    },
    isLoading: true,
    error: null
  });

  const [recentActivities, setRecentActivities] = useState<RecentActivity[]>([]);
  const [activitiesLoading, setActivitiesLoading] = useState(true);
  const [activitiesError, setActivitiesError] = useState<string | null>(null);

  // Hàm lấy thống kê từ API
  const fetchStats = async () => {
    try {
      const response = await api.get('/api/dashboard/stats');
      setStats({
        ...stats,
        userCount: response.data.user_count,
        roleCount: response.data.role_count,
        mfaPercentage: response.data.mfa_percentage,
        recentActivitiesCount: response.data.recent_activities_count,
        systemStatus: {
          apiServer: response.data.system_status.api_server,
          database: response.data.system_status.database,
          redisCache: response.data.system_status.redis_cache,
          ldapConnector: response.data.system_status.ldap_connector,
          oauthProvider: response.data.system_status.oauth_provider
        },
        isLoading: false,
        error: null
      });
    } catch (err) {
      // Trong trường hợp API chưa sẵn sàng, sử dụng dữ liệu mẫu cho môi trường phát triển
      if (process.env.NODE_ENV === 'development') {
        setStats({
          userCount: 156,
          roleCount: 12,
          mfaPercentage: 85,
          recentActivitiesCount: 324,
          systemStatus: {
            apiServer: 'up',
            database: 'up',
            redisCache: 'up',
            ldapConnector: 'degraded',
            oauthProvider: 'up'
          },
          isLoading: false,
          error: null
        });
      } else {
        setStats({
          ...stats,
          isLoading: false,
          error: 'Không thể lấy thống kê. Vui lòng thử lại sau.'
        });
      }
    }
  };

  // Hàm lấy hoạt động gần đây từ API
  const fetchRecentActivities = async () => {
    try {
      const response = await api.get('/api/dashboard/activities');
      setRecentActivities(response.data.activities);
      setActivitiesLoading(false);
      setActivitiesError(null);
    } catch (err) {
      // Trong trường hợp API chưa sẵn sàng, sử dụng dữ liệu mẫu cho môi trường phát triển
      if (process.env.NODE_ENV === 'development') {
        setRecentActivities([
          {
            id: '1',
            type: 'user_added',
            description: 'Admin đã thêm người dùng "Nguyễn Văn A"',
            timestamp: new Date(Date.now() - 5 * 60 * 1000).toISOString(),
            icon: 'user-plus'
          },
          {
            id: '2',
            type: 'role_changed',
            description: 'Người dùng "Trần Thị B" được thêm vào vai trò "Quản lý"',
            timestamp: new Date(Date.now() - 60 * 60 * 1000).toISOString(),
            icon: 'shield'
          },
          {
            id: '3',
            type: 'mfa_setup',
            description: 'Người dùng "Lê Văn C" đã bật xác thực đa yếu tố',
            timestamp: new Date(Date.now() - 3 * 60 * 60 * 1000).toISOString(),
            icon: 'lock'
          },
          {
            id: '4',
            type: 'security_alert',
            description: 'Phát hiện nhiều lần đăng nhập thất bại từ IP: 103.21.xx.xx',
            timestamp: new Date(Date.now() - 5 * 60 * 60 * 1000).toISOString(),
            icon: 'alert-triangle'
          },
          {
            id: '5',
            type: 'settings_updated',
            description: 'Admin đã thay đổi cài đặt chính sách mật khẩu',
            timestamp: new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString(),
            icon: 'settings'
          }
        ]);
        setActivitiesLoading(false);
        setActivitiesError(null);
      } else {
        setActivitiesLoading(false);
        setActivitiesError('Không thể lấy danh sách hoạt động. Vui lòng thử lại sau.');
      }
    }
  };

  // Gọi API khi component được mount
  useEffect(() => {
    fetchStats();
    fetchRecentActivities();
  }, []);

  // Hàm format timestamp thành văn bản thân thiện
  const formatTimeAgo = (timestamp: string) => {
    const now = new Date();
    const activityTime = new Date(timestamp);
    const diffInSeconds = Math.floor((now.getTime() - activityTime.getTime()) / 1000);
    
    if (diffInSeconds < 60) {
      return 'vừa xong';
    } else if (diffInSeconds < 3600) {
      const minutes = Math.floor(diffInSeconds / 60);
      return `${minutes} phút trước`;
    } else if (diffInSeconds < 86400) {
      const hours = Math.floor(diffInSeconds / 3600);
      return `${hours} giờ trước`;
    } else {
      const days = Math.floor(diffInSeconds / 86400);
      return `${days} ngày trước`;
    }
  };

  return {
    stats,
    recentActivities,
    activitiesLoading,
    activitiesError,
    formatTimeAgo,
    refreshStats: fetchStats,
    refreshActivities: fetchRecentActivities
  };
};

export default useDashboardStats;