export type UserRole = 'Frontend' | 'Backend' | 'Fullstack' | 'Designer' | 'QA' | 'PM';

export interface User {
  id: string;
  email: string;
  name: string;
  role: UserRole | null;
  skills: string[];
  looking_for_team: boolean;
  team_id: string | null;
  is_organizer: boolean;
  created_at: string;
}

export interface CreateUserDTO {
  name: string;
  email: string;
  password: string;
}

export interface LoginDTO {
  email: string;
  password: string;
}

export interface RegisterResponse {
  id: number;
}

export interface AuthTokenResponse {
  token: string;
}

export interface UpdateProfileDTO {
  name?: string;
  role?: UserRole;
  skills?: string[];
  looking_for_team?: boolean;
}
