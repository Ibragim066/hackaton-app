import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button, Input } from '@/shared/ui';
import { ideaApi } from '@/entities/idea/api/idea-api';
import type { CreateIdeaDTO } from '@/entities/idea/model/types';

export function CreateIdeaForm() {
  const queryClient = useQueryClient();
  const [form, setForm] = useState<CreateIdeaDTO>({ title: '', description: '' });
  const [error, setError] = useState('');

  const mutation = useMutation({
    mutationFn: async (data: CreateIdeaDTO) => {
      const idea = await ideaApi.create(data);
      return ideaApi.changeStatus(idea.id, 'voting');
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
      setForm({ title: '', description: '' });
    },
    onError: (err) => {
      setError(err.message || 'Ошибка создания идеи');
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!form.title.trim()) {
      setError('Название идеи обязательно');
      return;
    }
    mutation.mutate(form);
  };

  return (
    <form onSubmit={handleSubmit} className="mx-auto flex w-full max-w-md flex-col gap-4">
      <h2 className="text-2xl font-bold">Предложить идею</h2>
      {error && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600">{error}</div>
      )}
      <Input
        label="Название идеи"
        value={form.title}
        onChange={(e) => setForm({ ...form, title: e.target.value })}
        required
      />
      <div className="flex flex-col gap-1">
        <label className="text-sm font-semibold text-[#2f362d]">Описание</label>
        <textarea
          value={form.description}
          onChange={(e) => setForm({ ...form, description: e.target.value })}
          className="rounded-lg border border-[#cfd8c6] bg-white px-3 py-2 text-sm text-[#10120f] focus:border-[#10120f] focus:outline-none focus:ring-2 focus:ring-[#b6ff2e]"
          rows={3}
          required
        />
      </div>
      <Button type="submit" disabled={mutation.isPending} className="w-full">
        {mutation.isPending ? 'Публикация...' : 'Опубликовать'}
      </Button>
    </form>
  );
}
