import { Card, Badge } from '@/shared/ui';
import type { User } from '@/entities/user/model/types';

interface ParticipantCardProps {
  user: User;
}

const roleLabels: Record<string, string> = {
  Frontend: 'Фронтенд',
  Backend: 'Бэкенд',
  Fullstack: 'Фуллстек',
  Designer: 'Дизайнер',
  QA: 'QA',
  PM: 'PM',
};

export function ParticipantCard({ user }: ParticipantCardProps) {
  return (
    <Card>
      <div className="flex items-start justify-between">
        <h3 className="text-lg font-black text-[#10120f]">{user.name}</h3>
        {user.role && (
          <Badge variant="primary">{roleLabels[user.role] || user.role}</Badge>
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
