"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import { useRouter } from "next/navigation";
import { api, ApiError } from "@/lib/api";
import type {
  ApiResponse,
  LoginRequest,
  LoginResponse,
  RefreshTokenResponse,
  User,
  UserResponse,
} from "@/types/api";

interface AuthState {
  user: User | null;
  isLoading: boolean;
  isAuthenticated: boolean;
}

interface AuthContextValue extends AuthState {
  login: (credentials: LoginRequest) => Promise<LoginResponse>;
  logout: () => void;
  refreshToken: () => Promise<void>;
  setUser: (user: User) => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

const TOKEN_KEYS = {
  access: "access_token",
  refresh: "refresh_token",
} as const;

function getStoredToken(key: string): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem(key);
}

function storeTokens(accessToken: string, refreshToken: string): void {
  localStorage.setItem(TOKEN_KEYS.access, accessToken);
  localStorage.setItem(TOKEN_KEYS.refresh, refreshToken);
}

function clearTokens(): void {
  localStorage.removeItem(TOKEN_KEYS.access);
  localStorage.removeItem(TOKEN_KEYS.refresh);
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const [state, setState] = useState<AuthState>({
    user: null,
    isLoading: true,
    isAuthenticated: false,
  });

  const refreshToken = useCallback(async () => {
    const storedRefresh = getStoredToken(TOKEN_KEYS.refresh);
    if (!storedRefresh) {
      setState({ user: null, isLoading: false, isAuthenticated: false });
      return;
    }

    try {
      const response = await api.post<ApiResponse<RefreshTokenResponse>>(
        "/api/v1/auth/refresh",
        { refresh_token: storedRefresh }
      );

      storeTokens(response.data.access_token, response.data.refresh_token);

      const userResponse = await api.get<ApiResponse<UserResponse>>(
        "/api/v1/auth/me"
      );

      setState({
        user: userResponse.data.user,
        isLoading: false,
        isAuthenticated: true,
      });
    } catch {
      clearTokens();
      setState({ user: null, isLoading: false, isAuthenticated: false });
    }
  }, []);

  useEffect(() => {
    const accessToken = getStoredToken(TOKEN_KEYS.access);
    const refreshTokenValue = getStoredToken(TOKEN_KEYS.refresh);

    if (accessToken) {
      api
        .get<ApiResponse<UserResponse>>("/api/v1/auth/me")
        .then((response) => {
          setState({
            user: response.data.user,
            isLoading: false,
            isAuthenticated: true,
          });
        })
        .catch(() => {
          if (refreshTokenValue) {
            refreshToken();
          } else {
            clearTokens();
            setState({ user: null, isLoading: false, isAuthenticated: false });
          }
        });
    } else if (refreshTokenValue) {
      refreshToken();
    } else {
      setState({ user: null, isLoading: false, isAuthenticated: false });
    }
  }, [refreshToken]);

  const login = useCallback(
    async (credentials: LoginRequest): Promise<LoginResponse> => {
      const response = await api.post<ApiResponse<LoginResponse>>(
        "/api/v1/auth/login",
        credentials
      );

      const data = response.data;

      if (data.mfa_required) {
        return data;
      }

      storeTokens(data.access_token, data.refresh_token);
      setState({
        user: data.user,
        isLoading: false,
        isAuthenticated: true,
      });

      return data;
    },
    []
  );

  const logout = useCallback(() => {
    clearTokens();
    setState({ user: null, isLoading: false, isAuthenticated: false });
    router.push("/login");
  }, [router]);

  const setUser = useCallback((user: User) => {
    setState((prev) => ({ ...prev, user }));
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({
      ...state,
      login,
      logout,
      refreshToken,
      setUser,
    }),
    [state, login, logout, refreshToken, setUser]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return context;
}

export { ApiError };
