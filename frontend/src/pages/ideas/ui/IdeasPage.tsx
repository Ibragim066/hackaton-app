import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { ideaApi } from '@/entities/idea/api/idea-api';
import { IdeaCard } from '@/widgets/idea-card/ui/IdeaCard';
import { IdeasTop } from '@/widgets/ideas-top/ui/IdeasTop';
import { CreateIdeaForm } from '@/features/ideas/ui/CreateIdeaForm';
import { Spinner, Button } from '@/shared/ui';
import { useAuthStore } from '@/entities/user/model/store';
import type { IdeaStatus } from '@/entities/idea/model/types';

const statusFilters: { value: string; label: string }[] = [
  { value: '', label: 'Все' },
  { value: 'voting', label: 'Голосование' },
  { value: 'draft', label: 'Черновики' },
  { value: 'approved', label: 'Одобрено' },
  { value: 'in_progress', label: 'В работе' },
];

export function IdeasPage() {
  const navigate = useNavigate();
  const { isAuthenticated } = useAuthStore();
  const [statusFilter, setStatusFilter] = useState<string>('');
  const [showCreateForm, setShowCreateForm] = useState(false);

  const { data: ideas, isLoading } = useQuery({
    queryKey: ['ideas', statusFilter],
    queryFn: () => ideaApi.getAll(statusFilter as IdeaStatus | undefined),
  });

  const handleCreateIdea = () => {
    if (!isAuthenticated()) {
      navigate('/register', { state: { from: '/ideas' } });
      return;
    }

    setShowCreateForm(!showCreateForm);
  };

  return (
    <div className="py-8">
      <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-black text-[#10120f]">Идеи</h1>
          <p className="mt-1 text-sm text-[#5f675c]">Публикуйте черновики, выводите идеи на голосование и смотрите лидеров.</p>
        </div>
        <Button onClick={handleCreateIdea} className="w-full sm:w-auto">
          {showCreateForm ? 'Отмена' : 'Предложить идею'}
        </Button>
      </div>

      {showCreateForm && (
        <div className="mb-6">
          <CreateIdeaForm />
        </div>
      )}

      <IdeasTop />

      <div className="flex gap-2 mb-6 flex-wrap">
        {statusFilters.map((f) => (
          <Button
            key={f.value}
            variant={statusFilter === f.value ? 'primary' : 'secondary'}
            size="sm"
            onClick={() => setStatusFilter(f.value)}
          >
            {f.label}
          </Button>
        ))}
      </div>

      {isLoading && (
        <div className="flex justify-center py-12">
          <Spinner />
        </div>
      )}

      {(ideas?.length ?? 0) === 0 && !isLoading && (
        <p className="text-center text-gray-500 py-12">Пока нет идей</p>
      )}

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {ideas?.map((idea) => (
          <IdeaCard key={idea.id} idea={idea} />
        ))}
      </div>
    </div>
  );
}
