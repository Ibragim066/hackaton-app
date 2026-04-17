import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { teamApi } from '@/entities/team/api/team-api';
import { useAuthStore } from '@/entities/user/model/store';
import { Badge, Button, Card, Spinner } from '@/shared/ui';
import { InviteUserForm } from '@/features/teams/ui/InviteUserForm';
import { PendingInvites } from '@/features/teams/ui/PendingInvites';

export function TeamDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const user = useAuthStore((s) => s.user);
  const updateUser = useAuthStore((s) => s.updateUser);
  const queryClient = useQueryClient();

  const { data: team, isLoading } = useQuery({
    queryKey: ['team', id],
    queryFn: () => teamApi.getById(id!),
    enabled: !!id,
  });

  const leaveMutation = useMutation({
    mutationFn: () => teamApi.leave(id!),
    onSuccess: () => {
      updateUser({ team_id: null, looking_for_team: true });
      queryClient.invalidateQueries({ queryKey: ['teams'] });
      queryClient.invalidateQueries({ queryKey: ['team', id] });
      queryClient.invalidateQueries({ queryKey: ['participants'] });
      navigate('/teams');
    },
  });

  const isCaptain = user?.id === team?.captain_id;
  const isMember = team?.members.some((m) => m.id === user?.id);
  const isTeamFull = (team?.members.length ?? 0) >= 5;

  if (isLoading) {
    return (
      <div className="flex justify-center py-12">
        <Spinner />
      </div>
    );
  }

  if (!team) {
    return <p className="py-12 text-center text-[#5f675c]">Команда не найдена</p>;
  }

  return (
    <div className="mx-auto max-w-2xl py-8">
      <h1 className="mb-2 break-words text-2xl font-black text-[#10120f] sm:text-3xl">{team.name}</h1>
      {team.description && (
        <p className="mb-4 break-words text-[#5f675c]">{team.description}</p>
      )}

      <h2 className="mb-3 text-lg font-black text-[#10120f]">Участники ({team.members.length}/5)</h2>
      <div className="mb-6 flex flex-col gap-2">
        {team.members.map((member) => (
          <Card key={member.id}>
            <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0">
                <span className="font-black text-[#10120f]">{member.name}</span>
                {member.id === team.captain_id && (
                  <Badge variant="warning" className="ml-2 align-middle">Капитан</Badge>
                )}
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {member.role && <Badge variant="primary">{member.role}</Badge>}
                {member.skills.map((s) => (
                  <Badge key={s}>{s}</Badge>
                ))}
              </div>
            </div>
          </Card>
        ))}
      </div>

      {isCaptain && (
        <div className="mb-6">
          <PendingInvites teamId={id!} />
        </div>
      )}

      {isCaptain && (
        <div className="mb-6">
          {isTeamFull ? (
            <div className="rounded-lg border border-[#dce3d5] bg-[#f9fbf6] p-4">
              <p className="font-semibold text-[#10120f]">Команда заполнена</p>
              <p className="mt-1 text-sm text-[#5f675c]">
                В команде уже 5 участников, поэтому новые приглашения недоступны.
              </p>
            </div>
          ) : (
            <InviteUserForm teamId={id!} />
          )}
        </div>
      )}

      {isMember && (
        <div className="flex flex-col gap-2">
          {isCaptain && team.members.length > 1 && (
            <p className="text-sm text-[#5f675c]">
              После выхода капитана роль перейдёт следующему участнику команды.
            </p>
          )}
          <Button
            variant="danger"
            onClick={() => leaveMutation.mutate()}
            disabled={leaveMutation.isPending}
          >
            {leaveMutation.isPending ? 'Выход...' : 'Покинуть команду'}
          </Button>
          {leaveMutation.isError && (
            <p className="text-sm text-red-600">
              Не удалось выйти из команды. Попробуйте ещё раз.
            </p>
          )}
        </div>
      )}
    </div>
  );
}
