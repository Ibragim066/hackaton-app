import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { userApi } from '@/entities/user/api/user-api';
import { useAuthStore } from '@/entities/user/model/store';
import { Badge, Button, Card, Input, Spinner } from '@/shared/ui';
import { teamApi } from '@/entities/team/api/team-api';

interface InviteUserFormProps {
  teamId: string;
}

const roleLabels: Record<string, string> = {
  frontend: 'Фронтенд',
  backend: 'Бэкенд',
  fullstack: 'Фуллстек',
  designer: 'Дизайнер',
  qa: 'QA',
  pm: 'PM',
};

export function InviteUserForm({ teamId }: InviteUserFormProps) {
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((s) => s.user);
  const [search, setSearch] = useState('');
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [invitedIds, setInvitedIds] = useState<string[]>([]);

  const { data: participants, isLoading } = useQuery({
    queryKey: ['participants', 'invite-picker'],
    queryFn: () => userApi.getParticipants(),
  });

  const mutation = useMutation({
    mutationFn: (uid: string) => teamApi.invite(teamId, uid),
    onSuccess: (_, userId) => {
      queryClient.invalidateQueries({ queryKey: ['team', teamId] });
      queryClient.invalidateQueries({ queryKey: ['invites', 'outgoing'] });
      setInvitedIds((current) => [...current, userId]);
      setSuccess('Приглашение отправлено');
      setTimeout(() => setSuccess(''), 3000);
    },
    onError: (err) => {
      setError(err.message || 'Ошибка отправки приглашения');
      setTimeout(() => setError(''), 3000);
    },
  });

  const filteredParticipants = useMemo(() => {
    const normalizedSearch = search.trim().toLowerCase();

    return (participants ?? [])
      .filter((participant) => participant.id !== currentUser?.id)
      .filter((participant) => {
        if (!normalizedSearch) {
          return true;
        }
        return participant.name.toLowerCase().includes(normalizedSearch);
      });
  }, [currentUser?.id, invitedIds, participants, search]);

  return (
    <div className="flex flex-col gap-3">
      <div className="space-y-2">
        <Input
          placeholder="Поиск участника по имени"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
        <p className="text-xs text-[#5f675c]">
          Выбери участника из списка ниже. Приглашение отправится по кнопке на карточке.
        </p>
      </div>

      {error && <span className="text-xs text-red-600">{error}</span>}
      {success && <span className="text-xs text-green-600">{success}</span>}

      {isLoading && (
        <div className="flex justify-center py-4">
          <Spinner size="sm" />
        </div>
      )}

      {!isLoading && filteredParticipants.length === 0 && (
        <Card className="text-sm text-[#5f675c]">
          Подходящие участники не найдены.
        </Card>
      )}

      <div className="flex flex-col gap-2">
        {filteredParticipants.map((participant) => (
          <Card key={participant.id}>
            <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <h4 className="text-base font-black text-[#10120f]">{participant.name}</h4>
                  {participant.team_role && (
                    <Badge variant="primary">
                      {roleLabels[participant.team_role] || participant.team_role}
                    </Badge>
                  )}
                  {participant.looking_for_team ? (
                    <Badge variant="success">Ищет команду</Badge>
                  ) : (
                    <Badge variant="warning">Не ищет команду</Badge>
                  )}
                  {participant.team_id && (
                    <Badge variant="warning">Уже в команде</Badge>
                  )}
                  {invitedIds.includes(participant.id) && (
                    <Badge variant="success">Приглашение отправлено</Badge>
                  )}
                </div>

                {participant.bio && (
                  <p className="mt-1 text-sm text-[#5f675c]">{participant.bio}</p>
                )}

                <div className="mt-2 flex flex-wrap gap-1">
                  {participant.skills.map((skill) => (
                    <Badge key={skill}>{skill}</Badge>
                  ))}
                  {participant.skills.length === 0 && (
                    <span className="text-xs text-[#5f675c]">Навыки не указаны</span>
                  )}
                </div>
              </div>

              <Button
                type="button"
                size="sm"
                className="w-full sm:w-auto"
                disabled={
                  mutation.isPending ||
                  Boolean(participant.team_id) ||
                  invitedIds.includes(participant.id)
                }
                onClick={() => {
                  setError('');
                  setSuccess('');
                  mutation.mutate(participant.id);
                }}
              >
                {invitedIds.includes(participant.id)
                  ? 'Отправлено'
                  : mutation.isPending
                    ? 'Отправка...'
                    : participant.team_id
                      ? 'Недоступно'
                      : 'Пригласить'}
              </Button>
            </div>
          </Card>
        ))}
      </div>
    </div>
  );
}
