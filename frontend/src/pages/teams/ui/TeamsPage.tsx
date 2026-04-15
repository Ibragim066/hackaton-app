import { useQuery } from '@tanstack/react-query';
import { teamApi } from '@/entities/team/api/team-api';
import { TeamCard } from '@/widgets/team-card/ui/TeamCard';
import { Spinner, Button } from '@/shared/ui';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '@/entities/user/model/store';

export function TeamsPage() {
  const navigate = useNavigate();
  const { user, isAuthenticated } = useAuthStore();

  const { data: teams, isLoading } = useQuery({
    queryKey: ['teams'],
    queryFn: () => teamApi.getAll(),
  });

  const handleCreateTeam = () => {
    if (!isAuthenticated()) {
      navigate('/register', { state: { from: '/teams/new' } });
      return;
    }

    navigate('/teams/new');
  };

  return (
    <div className="py-8">
      <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-black text-[#10120f]">Команды</h1>
          <p className="mt-1 text-sm text-[#5f675c]">Собирайте состав, приглашайте участников и держите команду в одном месте.</p>
        </div>
        {!user?.team_id && (
          <Button onClick={handleCreateTeam} className="w-full sm:w-auto">Создать команду</Button>
        )}
      </div>

      {isLoading && (
        <div className="flex justify-center py-12">
          <Spinner />
        </div>
      )}

      {teams && teams.length === 0 && (
        <p className="text-center text-gray-500 py-12">Пока нет команд</p>
      )}

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {teams?.map((team) => (
          <TeamCard key={team.id} team={team} />
        ))}
      </div>
    </div>
  );
}
