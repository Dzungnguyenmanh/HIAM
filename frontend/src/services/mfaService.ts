import apiClient from './api';

// Định nghĩa interface cho MFA Method
export interface MfaMethod {
  id: string;
  name: string;
  enabled: boolean;
  recommended: boolean;
}

// Định nghĩa interface cho MFA Setup
export interface TotpSetupResponse {
  secret: string;
  qr_code: string;
  verification_code: string;
}

export interface WebAuthnSetupResponse {
  challenge: string;
  rp: {
    id: string;
    name: string;
  };
  user: {
    id: string;
    name: string;
    displayName: string;
  };
}

// Định nghĩa interface cho thông tin MFA của người dùng
export interface UserMfa {
  user_id: number;
  username: string;
  mfa_enabled: boolean;
  methods: {
    id: string;
    enabled: boolean;
    last_used: string | null;
  }[];
}

class MfaService {
  /**
   * Lấy danh sách các phương thức MFA
   */
  async getMfaMethods(): Promise<MfaMethod[]> {
    try {
      const response = await apiClient.get('/mfa/methods');
      return response.data.methods;
    } catch (error) {
      console.error('Failed to fetch MFA methods:', error);
      throw error;
    }
  }

  /**
   * Thiết lập TOTP cho người dùng
   */
  async setupTotp(): Promise<TotpSetupResponse> {
    try {
      const response = await apiClient.post('/mfa/totp/setup');
      return response.data;
    } catch (error) {
      console.error('Failed to setup TOTP:', error);
      throw error;
    }
  }

  /**
   * Xác minh mã TOTP
   */
  async verifyTotp(code: string): Promise<{ success: boolean; message: string }> {
    try {
      const response = await apiClient.post('/mfa/totp/verify', { code });
      return response.data;
    } catch (error) {
      console.error('Failed to verify TOTP:', error);
      throw error;
    }
  }

  /**
   * Thiết lập WebAuthn/FIDO2 cho người dùng
   */
  async setupWebAuthn(): Promise<WebAuthnSetupResponse> {
    try {
      const response = await apiClient.post('/mfa/webauthn/setup');
      return response.data;
    } catch (error) {
      console.error('Failed to setup WebAuthn:', error);
      throw error;
    }
  }

  /**
   * Xác minh WebAuthn
   */
  async verifyWebAuthn(credential: any): Promise<{ success: boolean; message: string }> {
    try {
      const response = await apiClient.post('/mfa/webauthn/verify', { credential });
      return response.data;
    } catch (error) {
      console.error('Failed to verify WebAuthn:', error);
      throw error;
    }
  }

  /**
   * Lấy mã khôi phục
   */
  async getRecoveryCodes(): Promise<{ recovery_codes: string[] }> {
    try {
      const response = await apiClient.get('/mfa/recovery');
      return response.data;
    } catch (error) {
      console.error('Failed to get recovery codes:', error);
      throw error;
    }
  }

  /**
   * Tạo mã khôi phục mới
   */
  async generateRecoveryCodes(): Promise<{ recovery_codes: string[] }> {
    try {
      const response = await apiClient.post('/mfa/recovery');
      return response.data;
    } catch (error) {
      console.error('Failed to generate recovery codes:', error);
      throw error;
    }
  }

  /**
   * Xác minh mã khôi phục
   */
  async verifyRecoveryCode(code: string): Promise<{ success: boolean }> {
    try {
      const response = await apiClient.post('/mfa/recovery/verify', { code });
      return response.data;
    } catch (error) {
      console.error('Failed to verify recovery code:', error);
      throw error;
    }
  }

  /**
   * Lấy thông tin MFA của người dùng
   */
  async getUserMfa(userId: number): Promise<UserMfa> {
    try {
      const response = await apiClient.get(`/mfa/user/${userId}`);
      return response.data;
    } catch (error) {
      console.error(`Failed to fetch MFA for user ${userId}:`, error);
      throw error;
    }
  }

  /**
   * Bật/tắt phương thức MFA cho người dùng
   */
  async toggleMfaMethod(userId: number, methodId: string, enabled: boolean): Promise<UserMfa> {
    try {
      const response = await apiClient.patch(`/mfa/user/${userId}/method/${methodId}`, { enabled });
      return response.data;
    } catch (error) {
      console.error(`Failed to toggle MFA method for user ${userId}:`, error);
      throw error;
    }
  }

  /**
   * Bắt buộc người dùng thiết lập MFA
   */
  async enforceMfa(userId: number): Promise<void> {
    try {
      await apiClient.post(`/mfa/enforce/${userId}`);
    } catch (error) {
      console.error(`Failed to enforce MFA for user ${userId}:`, error);
      throw error;
    }
  }

  /**
   * Vô hiệu hóa tất cả các phương thức MFA của người dùng
   */
  async disableAllMfa(userId: number): Promise<void> {
    try {
      await apiClient.post(`/mfa/disable-all/${userId}`);
    } catch (error) {
      console.error(`Failed to disable all MFA for user ${userId}:`, error);
      throw error;
    }
  }
}

export default new MfaService();