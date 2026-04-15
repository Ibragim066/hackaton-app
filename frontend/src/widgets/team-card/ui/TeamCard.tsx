import { Link } from 'react-router-dom';
import { Card, Badge } from '@/shared/ui';
import type { TeamListItem } from '@/entities/team/model/types';

interface TeamCardProps {
  team: TeamListItem;
}

export function TeamCard({ team }: TeamCardProps) {
  return (
    <Link to={`/teams/${team.id}`}>
      <Card onClick={undefined} className="transition-all hover:border-[#10120f] hover:shadow-[0_10px_30px_rgba(16,18,15,0.10)]">
        <div className="flex items-start justify-between gap-3">
          <h3 className="min-w-0 break-words text-lg font-black text-[#10120f]">{team.name}</h3>
          <Badge variant="primary" className="shrink-0">{team.member_count}/5</Badge>
        </div>
        <p className="mt-1 text-sm text-[#5f675c]">
          Капитан: {team.captain.name}
        </p>
      </Card>
    </Link>
  );
}
