import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button, Input } from '@/shared/ui';
import { teamApi } from '@/entities/team/api/team-api';

interface InviteUserFormProps {
  teamId: string;
}

export function InviteUserForm({ teamId }: InviteUserFormProps) {
  const queryClient = useQueryClient();
  const [userId, setUserId] = useState('');
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const mutation = useMutation({
    mutationFn: (uid: string) => teamApi.invite(teamId, uid),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['team', teamId] });
      setSuccess('Приглашение отправлено');
      setUserId('');
      setTimeout(() => setSuccess(''), 3000);
    },
    onError: (err) => {
      setError(err.message || 'Ошибка отправки приглашения');
      setTimeout(() => setError(''), 3000);
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    if (!userId.trim()) return;
    mutation.mutate(userId);
  };

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-2">
      <div className="grid gap-2 sm:grid-cols-[1fr_auto]">
        <Input
          placeholder="ID участника"
          value={userId}
          onChange={(e) => setUserId(e.target.value)}
        />
        <Button type="submit" disabled={mutation.isPending} size="sm" className="w-full sm:w-auto">
          Пригласить
        </Button>
      </div>
      {error && <span className="text-xs text-red-600">{error}</span>}
      {success && <span className="text-xs text-green-600">{success}</span>}
    </form>
  );
}
