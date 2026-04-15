import { api } from '@/shared/api/client';
import type { Team, TeamListItem, CreateTeamDTO } from '../model/types';

export const teamApi = {
  create: (data: CreateTeamDTO) =>
    api.post<Team>('/teams', data),

  getAll: () =>
    api.get<TeamListItem[]>('/teams'),

  getById: (id: string) =>
    api.get<Team>(`/teams/${id}`),

  invite: (teamId: string, userId: string) =>
    api.post<{ invite_id: string; status: string }>(`/teams/${teamId}/invite`, { user_id: userId }),

  leave: (teamId: string) =>
    api.post<{ status: string }>(`/teams/${teamId}/leave`, {}),
};