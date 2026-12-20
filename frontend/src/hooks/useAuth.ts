import { useEffect, useState } from 'react';
import type {
  AuthResult,
  AuthUser,
  LoginCredentials,
  RegisterCredentials,
} from '../types/auth.js';
import {
  getAccessToken,
  loginApi,
  logoutApi,
  onSessionChange,
  refreshSession,
  registerApi,
} from '../services/auth.js';

export interface UseAuthReturn {
  user: AuthUser | null;
  isAuthenticated: boolean;
  isAdmin: boolean;
  isLoading: boolean;
  /** Changes whenever the session starts or ends (useful as an effect dependency). */
  sessionKey: string;
  login: (credentials: LoginCredentials) => Promise<AuthResult>;
  register: (credentials: RegisterCredentials) => Promise<AuthResult>;
  logout: () => Promise<void>;
}

export function useAuth(): UseAuthReturn {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [isLoading, setIsLoading] = useState<boolean>(true);

  useEffect(() => {
    let isMounted: boolean = true;

    // Keeps React state in sync with silent renewals, revocations and logout.
    const unsubscribe: () => void = onSessionChange((next: AuthUser | null) => {
      if (isMounted) {
        setUser(next);
      }
    });

    // Restore the session from the httpOnly refresh cookie, if any.
    void refreshSession().finally(() => {
      if (isMounted) {
        setIsLoading(false);
      }
    });

    return () => {
      isMounted = false;
      unsubscribe();
    };
  }, []);

  const login = async (credentials: LoginCredentials): Promise<AuthResult> => {
    setIsLoading(true);
    const result: AuthResult = await loginApi(credentials);
    setIsLoading(false);
    return result;
  };

  const register = async (credentials: RegisterCredentials): Promise<AuthResult> => {
    setIsLoading(true);
    const result: AuthResult = await registerApi(credentials);
    setIsLoading(false);
    return result;
  };

  const logout = async (): Promise<void> => {
    await logoutApi();
  };

  return {
    user,
    isAuthenticated: user !== null && getAccessToken() !== null,
    isAdmin: user?.role === 'ADMIN',
    isLoading,
    sessionKey: user ? user.id : 'anonymous',
    login,
    register,
    logout,
  };
}
