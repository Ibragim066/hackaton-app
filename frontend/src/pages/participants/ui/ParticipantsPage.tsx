import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { userApi } from '@/entities/user/api/user-api';
import { ParticipantCard } from '@/widgets/participant-card/ui/ParticipantCard';
import { Spinner, Select, Input } from '@/shared/ui';

const roleOptions = [
  { value: '', label: 'Все роли' },
  { value: 'Frontend', label: 'Фронтенд' },
  { value: 'Backend', label: 'Бэкенд' },
  { value: 'Fullstack', label: 'Фуллстек' },
  { value: 'Designer', label: 'Дизайнер' },
  { value: 'QA', label: 'QA' },
  { value: 'PM', label: 'PM' },
];

export function ParticipantsPage() {
  const [roleFilter, setRoleFilter] = useState('');
  const [skillFilter, setSkillFilter] = useState('');

  const { data: participants, isLoading } = useQuery({
    queryKey: ['participants', roleFilter, skillFilter],
    queryFn: () =>
      userApi.getParticipants({
        role: roleFilter || undefined,
        skill: skillFilter || undefined,
        looking: true,
      }),
  });

  return (
    <div className="py-8">
      <h1 className="text-2xl font-bold mb-6">Ищу тиму</h1>

      <div className="mb-6 grid gap-3 sm:grid-cols-2 md:flex md:flex-wrap">
        <div className="w-full md:w-48">
          <Select
            options={roleOptions}
            value={roleFilter}
            onChange={(e) => setRoleFilter(e.target.value)}
          />
        </div>
        <div className="w-full md:w-48">
          <Input
            placeholder="Навык, например React"
            value={skillFilter}
            onChange={(e) => setSkillFilter(e.target.value)}
          />
        </div>
      </div>

      {isLoading && (
        <div className="flex justify-center py-12">
          <Spinner />
        </div>
      )}

      {participants && participants.length === 0 && (
        <p className="text-center text-gray-500 py-12">Нет участников, ищущих команду</p>
      )}

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {participants?.map((p) => (
          <ParticipantCard key={p.id} user={p} />
        ))}
      </div>
    </div>
  );
}
