import { api } from '@/shared/api/client';
import type { Idea, CreateIdeaDTO, VoteDTO, VoteResult, IdeaStatus } from '../model/types';

export const ideaApi = {
  create: (data: CreateIdeaDTO) =>
    api.post<Idea>('/ideas', data),

  getAll: (status?: IdeaStatus) => {
    const query = status ? `?status=${status}` : '';
    return api.get<Idea[]>(`/ideas${query}`);
  },

  getById: (id: string) =>
    api.get<Idea>(`/ideas/${id}`),

  update: (id: string, data: Partial<CreateIdeaDTO>) =>
    api.patch<Idea>(`/ideas/${id}`, data),

  vote: (id: string, data: VoteDTO) =>
    api.post<VoteResult>(`/ideas/${id}/vote`, data),
};