import { useQuery } from '@tanstack/react-query';
import { ideaApi } from '@/entities/idea/api/idea-api';
import { Card, Badge } from '@/shared/ui';

export function IdeasTop() {
  const { data: ideas, isLoading } = useQuery({
    queryKey: ['ideas', 'voting'],
    queryFn: () => ideaApi.getAll('voting'),
  });

  if (isLoading || !ideas || ideas.length === 0) {
    return null;
  }

  const topIdeas = [...ideas]
    .sort((a, b) => {
      const avgA = a.avg_score ?? 0;
      const avgB = b.avg_score ?? 0;
      return avgB - avgA;
    })
    .slice(0, 5);

  return (
    <div className="mb-8">
      <h2 className="mb-3 text-xl font-black text-[#10120f]">Топ-5 идей</h2>
      <div className="flex flex-col gap-2">
        {topIdeas.map((idea, index) => (
          <Card key={idea.id}>
            <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
              <div className="flex min-w-0 items-start gap-3">
                <span className="shrink-0 text-lg font-black text-[#7c3cff]">{index + 1}</span>
                <div className="min-w-0">
                  <span className="break-words font-black text-[#10120f]">{idea.title}</span>
                  <div className="text-sm text-[#5f675c]">
                    {idea.author?.name || 'Аноним'}
                  </div>
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-2 sm:shrink-0">
                <Badge variant="primary">
                  {(idea.avg_score ?? 0).toFixed(1)}
                </Badge>
                <Badge>
                  {idea.votes_count ?? 0} голосов
                </Badge>
              </div>
            </div>
          </Card>
        ))}
      </div>
    </div>
  );
}
