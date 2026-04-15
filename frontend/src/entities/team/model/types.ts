export interface Team {
  id: string;
  name: string;
  description: string;
  captain_id: string;
  members: TeamMember[];
  created_at: string;
}

export interface TeamMember {
  id: string;
  name: string;
  role: string;
  skills: string[];
}

export interface TeamListItem {
  id: string;
  name: string;
  member_count: number;
  captain: {
    id: string;
    name: string;
  };
}

export interface CreateTeamDTO {
  name: string;
  description?: string;
}