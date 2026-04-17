import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { inviteApi } from '@/entities/invite/api/invite-api';
import { teamApi } from '@/entities/team/api/team-api';
import { useAuthStore } from '@/entities/user/model/store';
import { Button, Card, Badge, Spinner } from '@/shared/ui';

export function IncomingInvites() {
  const queryClient = useQueryClient();
  const updateUser = useAuthStore((s) => s.updateUser);

  const { data: invites, isLoading } = useQuery({
    queryKey: ['invites', 'incoming'],
    queryFn: () => inviteApi.getIncoming(),
    refetchInterval: 5000,
    refetchOnWindowFocus: true,
  });

  const pendingInvites = invites?.filter(
    (inv) => inv.status === 'approved'
  );

  const acceptMutation = useMutation({
    mutationFn: (inviteId: string) => inviteApi.accept(inviteId),
    onSuccess: (result) => {
      updateUser({ team_id: result.team_id, looking_for_team: false });
      queryClient.invalidateQueries({ queryKey: ['invites', 'incoming'] });
      queryClient.invalidateQueries({ queryKey: ['teams'] });
      queryClient.invalidateQueries({ queryKey: ['participants'] });
    },
  });

  const declineMutation = useMutation({
    mutationFn: (inviteId: string) => inviteApi.decline(inviteId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['invites', 'incoming'] });
    },
  });

  if (isLoading) {
    return <Spinner size="sm" />;
  }

  if (!pendingInvites || pendingInvites.length === 0) {
    return null;
  }

  return (
    <div className="mb-6">
      <h3 className="text-lg font-semibold mb-3">Входящие приглашения</h3>
      <div className="flex flex-col gap-2">
        {pendingInvites.map((invite) => (
          <InviteCard
            key={invite.invite_id}
            invite={invite}
            onAccept={() => acceptMutation.mutate(invite.invite_id)}
            onDecline={() => declineMutation.mutate(invite.invite_id)}
            isAccepting={acceptMutation.isPending}
            isDeclining={declineMutation.isPending}
          />
        ))}
      </div>
    </div>
  );
}

function InviteCard({
  invite,
  onAccept,
  onDecline,
  isAccepting,
  isDeclining,
}: {
  invite: { invite_id: string; team_id: string; status: string };
  onAccept: () => void;
  onDecline: () => void;
  isAccepting: boolean;
  isDeclining: boolean;
}) {
  const { data: team } = useQuery({
    queryKey: ['team', invite.team_id],
    queryFn: () => teamApi.getById(invite.team_id),
  });

  return (
    <Card>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <span className="font-medium">{team?.name || 'Команда'}</span>
          <Badge variant="primary" className="ml-2 align-middle">Приглашение</Badge>
        </div>
        <div className="grid gap-2 sm:flex sm:shrink-0">
          <Button
            size="sm"
            variant="primary"
            className="w-full sm:w-auto"
            onClick={onAccept}
            disabled={isAccepting || isDeclining}
          >
            {isAccepting ? '...' : 'Принять'}
          </Button>
          <Button
            size="sm"
            variant="danger"
            className="w-full sm:w-auto"
            onClick={onDecline}
            disabled={isAccepting || isDeclining}
          >
            {isDeclining ? '...' : 'Отклонить'}
          </Button>
        </div>
      </div>
    </Card>
  );
}
