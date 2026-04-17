import { api } from '@/shared/api/client';
import type {
  AuthTokenResponse,
  CreateUserDTO,
  LoginDTO,
  RegisterResponse,
  UpdateProfileDTO,
  User,
} from '../model/types';

export const userApi = {
  register: (data: CreateUserDTO) =>
    api.post<RegisterResponse>('/auth/register', data),

  login: (data: LoginDTO) =>
    api.post<AuthTokenResponse>('/auth/login', data),

  refresh: () =>
    api.post<AuthTokenResponse>('/auth/refresh', {}),

  logout: () =>
    api.post<void>('/auth/logout', {}),

  getProfile: () =>
    api.get<User>('/profile/me'),

  updateProfile: (data: UpdateProfileDTO) =>
    api.put<User>('/profile/me', data),

  getParticipants: (params?: { role?: string; skill?: string; looking?: boolean }) => {
    const searchParams = new URLSearchParams();
    if (params?.role) searchParams.set('role', params.role);
    if (params?.skill) searchParams.set('skill', params.skill);
    if (params?.looking) searchParams.set('looking', 'true');
    const query = searchParams.toString();
    return api.get<User[]>(`/participants${query ? `?${query}` : ''}`);
  },
};
