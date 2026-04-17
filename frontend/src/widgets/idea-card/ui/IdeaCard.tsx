import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, Badge, Button, Input } from '@/shared/ui';
import { ideaApi } from '@/entities/idea/api/idea-api';
import { useAuthStore } from '@/entities/user/model/store';
import type { Idea, IdeaStatus } from '@/entities/idea/model/types';

interface IdeaCardProps {
  idea: Idea;
}

const statusLabels: Record<string, string> = {
  draft: 'Черновик',
  voting: 'Голосование',
  approved: 'Одобрено',
  in_progress: 'В работе',
};

const statusVariants: Record<string, 'default' | 'primary' | 'success' | 'warning'> = {
  draft: 'default',
  voting: 'primary',
  approved: 'success',
  in_progress: 'warning',
};

export function IdeaCard({ idea }: IdeaCardProps) {
  const user = useAuthStore((s) => s.user);
  const queryClient = useQueryClient();
  const [score, setScore] = useState(3);
  const [isEditing, setIsEditing] = useState(false);
  const [draftTitle, setDraftTitle] = useState(idea.title);
  const [draftDescription, setDraftDescription] = useState(idea.description);
  const [editError, setEditError] = useState('');
  const [voteError, setVoteError] = useState('');

  const isOwn = user?.id === idea.author_id;
  const isOrganizer = user?.system_role === 'organizer';
  const canVote = idea.status === 'voting' && !isOwn;
  const canEdit = idea.status === 'draft' && isOwn;
  const canPublish = idea.status === 'draft' && isOwn;
  const canApprove = idea.status === 'voting' && isOrganizer;
  const canStartProgress = idea.status === 'approved' && isOrganizer;
  const canReturnToDraft = idea.status === 'voting' && isOrganizer;

  const voteMutation = useMutation({
    mutationFn: (s: number) => ideaApi.vote(idea.id, { score: s }),
    onMutate: () => {
      setVoteError('');
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
    },
    onError: (err) => {
      setVoteError(err.message || 'Не удалось отправить голос');
    },
  });

  const updateMutation = useMutation({
    mutationFn: () => ideaApi.update(idea.id, {
      title: draftTitle.trim(),
      description: draftDescription.trim(),
    }),
    onSuccess: () => {
      setIsEditing(false);
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
    },
    onError: (err) => {
      setEditError(err.message || 'Не удалось сохранить идею');
    },
  });

  const statusMutation = useMutation({
    mutationFn: (status: IdeaStatus) => ideaApi.changeStatus(idea.id, status),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
    },
    onError: (err) => {
      setEditError(err.message || 'Не удалось изменить статус идеи');
    },
  });

  const startEditing = () => {
    setDraftTitle(idea.title);
    setDraftDescription(idea.description);
    setEditError('');
    setIsEditing(true);
  };

  const saveDraft = () => {
    setEditError('');
    if (!draftTitle.trim()) {
      setEditError('Название идеи обязательно');
      return;
    }
    if (!draftDescription.trim()) {
      setEditError('Описание идеи обязательно');
      return;
    }
    updateMutation.mutate();
  };

  return (
    <Card>
      <div className="flex items-start justify-between gap-3">
        {isEditing ? (
          <div className="min-w-0 flex-1">
            <Input
              value={draftTitle}
              onChange={(e) => setDraftTitle(e.target.value)}
              aria-label="Название идеи"
            />
          </div>
        ) : (
          <h3 className="min-w-0 break-words text-lg font-black text-[#10120f]">{idea.title}</h3>
        )}
        <Badge variant={statusVariants[idea.status]} className="shrink-0">
          {statusLabels[idea.status]}
        </Badge>
      </div>

      {isEditing ? (
        <div className="mt-2">
          <textarea
            value={draftDescription}
            onChange={(e) => setDraftDescription(e.target.value)}
            className="w-full rounded-lg border border-[#cfd8c6] bg-white px-3 py-2 text-sm text-[#10120f] focus:border-[#10120f] focus:outline-none focus:ring-2 focus:ring-[#b6ff2e]"
            rows={4}
            aria-label="Описание идеи"
          />
          {editError && <p className="mt-1 text-xs text-red-600">{editError}</p>}
          <div className="mt-3 grid gap-2 sm:flex">
            <Button
              size="sm"
              className="w-full sm:w-auto"
              onClick={saveDraft}
              disabled={updateMutation.isPending}
            >
              {updateMutation.isPending ? 'Сохранение...' : 'Сохранить'}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="secondary"
              className="w-full sm:w-auto"
              onClick={() => setIsEditing(false)}
              disabled={updateMutation.isPending}
            >
              Отмена
            </Button>
          </div>
        </div>
      ) : (
        <p className="mt-2 break-words text-sm text-[#5f675c]">{idea.description}</p>
      )}

      <p className="mt-2 text-xs text-[#7b8577]">
        Автор: {idea.author.name}
      </p>

      {canEdit && !isEditing && (
        <div className="mt-3 flex flex-wrap gap-2">
          <Button size="sm" variant="secondary" onClick={startEditing}>
            Редактировать черновик
          </Button>
          {canPublish && (
            <Button
              size="sm"
              onClick={() => {
                setEditError('');
                statusMutation.mutate('voting');
              }}
              disabled={statusMutation.isPending}
            >
              {statusMutation.isPending ? 'Публикация...' : 'Опубликовать в голосование'}
            </Button>
          )}
        </div>
      )}

      {!isEditing && (canApprove || canStartProgress || canReturnToDraft) && (
        <div className="mt-3 flex flex-wrap gap-2">
          {canApprove && (
            <>
              <Button
                size="sm"
                variant="primary"
                onClick={() => {
                  setEditError('');
                  statusMutation.mutate('approved');
                }}
                disabled={statusMutation.isPending}
              >
                Одобрить
              </Button>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => {
                  setEditError('');
                  statusMutation.mutate('draft');
                }}
                disabled={statusMutation.isPending}
              >
                Вернуть в черновик
              </Button>
            </>
          )}

          {canStartProgress && (
            <Button
              size="sm"
              variant="primary"
              onClick={() => {
                setEditError('');
                statusMutation.mutate('in_progress');
              }}
              disabled={statusMutation.isPending}
            >
              Перевести в работу
            </Button>
          )}
        </div>
      )}

      {!isEditing && editError && (
        <p className="mt-2 text-xs text-red-600">{editError}</p>
      )}

      {idea.status === 'voting' && (
        <div className="mt-3 border-t border-[#dce3d5] pt-3">
          <div className="flex flex-wrap items-center gap-2 text-sm text-[#5f675c]">
            <span>Средний балл: <strong>{idea.avg_score.toFixed(1)}</strong></span>
            <span>•</span>
            <span>{idea.votes_count} голосов</span>
          </div>

          {canVote && (
            <>
              <div className="mt-2 flex flex-wrap items-center gap-2">
                {[1, 2, 3, 4, 5].map((n) => (
                  <button
                    key={n}
                    onClick={() => setScore(n)}
                    className={`h-8 w-8 rounded-lg text-sm font-black transition-colors ${
                      n <= score
                        ? 'bg-[#10120f] text-[#b6ff2e]'
                        : 'bg-[#eef3e8] text-[#5f675c] hover:bg-[#dce3d5]'
                    }`}
                  >
                    {n}
                  </button>
                ))}
                <Button
                  size="sm"
                  className="w-full sm:w-auto"
                  onClick={() => voteMutation.mutate(score)}
                  disabled={voteMutation.isPending}
                >
                  {voteMutation.isPending ? 'Отправка...' : 'Голосовать'}
                </Button>
              </div>
              {voteError && (
                <p className="mt-2 text-xs text-red-600">{voteError}</p>
              )}
            </>
          )}

          {isOwn && (
            <p className="mt-2 text-xs text-[#7b8577]">Нельзя голосовать за свою идею</p>
          )}
        </div>
      )}
    </Card>
  );
}
