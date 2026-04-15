export type InviteStatus =
  | 'pending_captain'
  | 'approved'
  | 'rejected_captain'
  | 'accepted'
  | 'declined';

export interface Invite {
  invite_id: string;
  team_id: string;
  inviter_id: string;
  invitee_id: string;
  status: InviteStatus;
  created_at: string;
}

export interface CreateInviteDTO {
  user_id: string;
}