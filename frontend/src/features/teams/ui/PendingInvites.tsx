import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { inviteApi } from '@/entities/invite/api/invite-api';
import { Button, Card, Spinner, Badge } from '@/shared/ui';

interface PendingInvitesProps {
  teamId: string;
}

export function PendingInvites({ teamId }: PendingInvitesProps) {
  const queryClient = useQueryClient();

  const { data: outgoing, isLoading } = useQuery({
    queryKey: ['invites', 'outgoing'],
    queryFn: () => inviteApi.getOutgoing(),
  });

  const pendingInvites = outgoing?.filter(
    (inv) => inv.team_id === teamId && inv.status === 'pending_captain'
  );

  const approveMutation = useMutation({
    mutationFn: (inviteId: string) => inviteApi.approve(inviteId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['invites', 'outgoing'] });
      queryClient.invalidateQueries({ queryKey: ['team', teamId] });
    },
  });

  const rejectMutation = useMutation({
    mutationFn: (inviteId: string) => inviteApi.reject(inviteId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['invites', 'outgoing'] });
      queryClient.invalidateQueries({ queryKey: ['team', teamId] });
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
      <h3 className="text-lg font-semibold mb-3">Ожидающие приглашения</h3>
      <div className="flex flex-col gap-2">
        {pendingInvites.map((invite) => (
          <Card key={invite.invite_id}>
            <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0">
                <span className="block text-sm text-[#5f675c]">Приглашённый участник</span>
                <span className="block break-all font-medium text-[#10120f]">ID: {invite.invitee_id}</span>
                <Badge variant="warning" className="mt-2">Ожидает одобрения</Badge>
              </div>
              <div className="grid gap-2 sm:flex sm:shrink-0">
                <Button
                  size="sm"
                  variant="primary"
                  className="w-full sm:w-auto"
                  onClick={() => approveMutation.mutate(invite.invite_id)}
                  disabled={approveMutation.isPending || rejectMutation.isPending}
                >
                  Одобрить
                </Button>
                <Button
                  size="sm"
                  variant="danger"
                  className="w-full sm:w-auto"
                  onClick={() => rejectMutation.mutate(invite.invite_id)}
                  disabled={approveMutation.isPending || rejectMutation.isPending}
                >
                  Отклонить
                </Button>
              </div>
            </div>
          </Card>
        ))}
      </div>
    </div>
  );
}
