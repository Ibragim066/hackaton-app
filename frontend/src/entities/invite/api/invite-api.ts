import { api } from '@/shared/api/client';
import type { Invite } from '../model/types';

export const inviteApi = {
  approve: (inviteId: string) =>
    api.post<{ invite_id: string; status: string }>(`/invites/${inviteId}/approve`, {}),

  reject: (inviteId: string) =>
    api.post<{ invite_id: string; status: string }>(`/invites/${inviteId}/reject`, {}),

  accept: (inviteId: string) =>
    api.post<{ team_id: string; status: string }>(`/invites/${inviteId}/accept`, {}),

  decline: (inviteId: string) =>
    api.post<{ status: string }>(`/invites/${inviteId}/decline`, {}),

  getIncoming: () =>
    api.get<Invite[]>('/invites/incoming'),

  getOutgoing: () =>
    api.get<Invite[]>('/invites/outgoing'),
};