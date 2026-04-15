export type IdeaStatus = 'draft' | 'voting' | 'approved' | 'in_progress';

export interface Idea {
  id: string;
  title: string;
  description: string;
  author_id: string;
  author: {
    id: string;
    name: string;
  };
  status: IdeaStatus;
  avg_score: number;
  votes_count: number;
  created_at: string;
}

export interface CreateIdeaDTO {
  title: string;
  description: string;
}

export interface VoteDTO {
  score: number;
}

export interface VoteResult {
  idea_id: string;
  avg_score: number;
  votes_count: number;
}