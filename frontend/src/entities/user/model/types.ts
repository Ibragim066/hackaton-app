export type TeamRole = 'frontend' | 'backend' | 'fullstack' | 'designer' | 'qa' | 'pm';
export type SystemRole = 'participant' | 'captain' | 'organizer';

export interface User {
  id: string;
  email: string;
  name: string;
  bio: string;
  team_role: TeamRole | null;
  system_role: SystemRole;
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
  access_token?: string;
}

export interface UpdateProfileDTO {
  name: string;
  bio: string;
  team_role: TeamRole | null;
  skills: string[];
  looking_for_team: boolean;
}
