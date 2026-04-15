import { Card, Badge } from '@/shared/ui';
import type { User } from '@/entities/user/model/types';

interface ParticipantCardProps {
  user: User;
}

const roleLabels: Record<string, string> = {
  frontend: 'Фронтенд',
  backend: 'Бэкенд',
  fullstack: 'Фуллстек',
  designer: 'Дизайнер',
  qa: 'QA',
  pm: 'PM',
};

export function ParticipantCard({ user }: ParticipantCardProps) {
  return (
    <Card>
      <div className="flex items-start justify-between">
        <h3 className="text-lg font-black text-[#10120f]">{user.name}</h3>
        {user.team_role && (
          <Badge variant="primary">{roleLabels[user.team_role] || user.team_role}</Badge>
        )}
      </div>
      <div className="flex flex-wrap gap-1 mt-2">
        {user.skills.map((skill) => (
          <Badge key={skill} variant="default">{skill}</Badge>
        ))}
      </div>
    </Card>
  );
}
