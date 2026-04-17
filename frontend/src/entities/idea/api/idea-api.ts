import { api } from '@/shared/api/client';
import type { Idea, CreateIdeaDTO, VoteDTO, VoteResult, IdeaStatus } from '../model/types';

type IdeaResponse = Omit<Idea, 'id' | 'author_id' | 'author'> & {
  id: string | number;
  author_id: string | number;
  author?: {
    id: string | number;
    name: string;
  };
};

type VoteResultResponse = Omit<VoteResult, 'idea_id'> & {
  idea_id: string | number;
};

function normalizeIdea(idea: IdeaResponse): Idea {
  return {
    ...idea,
    id: String(idea.id),
    author_id: String(idea.author_id),
    avg_score: idea.avg_score ?? 0,
    votes_count: idea.votes_count ?? 0,
    author: {
      id: String(idea.author?.id ?? idea.author_id),
      name: idea.author?.name ?? 'Аноним',
    },
  };
}

function normalizeVoteResult(result: VoteResultResponse): VoteResult {
  return {
    ...result,
    idea_id: String(result.idea_id),
  };
}

export const ideaApi = {
  create: async (data: CreateIdeaDTO) =>
    normalizeIdea(await api.post<IdeaResponse>('/ideas', data)),

  getAll: async (status?: IdeaStatus) => {
    const query = status ? `?status=${status}` : '';
    const ideas = await api.get<IdeaResponse[]>(`/ideas${query}`);
    return ideas.map(normalizeIdea);
  },

  getById: async (id: string) =>
    normalizeIdea(await api.get<IdeaResponse>(`/ideas/${id}`)),

  update: async (id: string, data: Partial<CreateIdeaDTO>) =>
    normalizeIdea(await api.patch<IdeaResponse>(`/ideas/${id}`, data)),

  changeStatus: async (id: string, status: IdeaStatus) =>
    normalizeIdea(await api.patch<IdeaResponse>(`/ideas/${id}/status`, { status })),

  vote: async (id: string, data: VoteDTO) =>
    normalizeVoteResult(await api.post<VoteResultResponse>(`/ideas/${id}/vote`, data)),
};
