import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button, Input } from '@/shared/ui';
import { teamApi } from '@/entities/team/api/team-api';
import { useAuthStore } from '@/entities/user/model/store';
import type { CreateTeamDTO } from '@/entities/team/model/types';

export function CreateTeamForm() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const updateUser = useAuthStore((s) => s.updateUser);

  const [form, setForm] = useState<CreateTeamDTO>({ name: '', description: '' });
  const [error, setError] = useState('');

  const mutation = useMutation({
    mutationFn: (data: CreateTeamDTO) => teamApi.create(data),
    onSuccess: (team: { id: string }) => {
      updateUser({ team_id: team.id, looking_for_team: false });
      queryClient.invalidateQueries({ queryKey: ['teams'] });
      queryClient.invalidateQueries({ queryKey: ['participants'] });
      navigate(`/teams/${team.id}`);
    },
    onError: (err) => {
      setError(err.message || 'Ошибка создания команды');
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!form.name.trim()) {
      setError('Название команды обязательно');
      return;
    }
    mutation.mutate(form);
  };

  return (
    <form onSubmit={handleSubmit} className="mx-auto flex w-full max-w-md flex-col gap-4">
      <h2 className="text-2xl font-bold">Создать команду</h2>
      {error && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600">{error}</div>
      )}
      <Input
        label="Название команды"
        value={form.name}
        onChange={(e) => setForm({ ...form, name: e.target.value })}
        required
      />
      <div className="flex flex-col gap-1">
        <label className="text-sm font-semibold text-[#2f362d]">Описание (опционально)</label>
        <textarea
          value={form.description}
          onChange={(e) => setForm({ ...form, description: e.target.value })}
          className="rounded-lg border border-[#cfd8c6] bg-white px-3 py-2 text-sm text-[#10120f] focus:border-[#10120f] focus:outline-none focus:ring-2 focus:ring-[#b6ff2e]"
          rows={3}
        />
      </div>
      <Button type="submit" disabled={mutation.isPending} className="w-full">
        {mutation.isPending ? 'Создание...' : 'Создать команду'}
      </Button>
    </form>
  );
}
