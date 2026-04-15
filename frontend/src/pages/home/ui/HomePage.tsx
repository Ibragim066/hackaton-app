import { useNavigate } from 'react-router-dom';
import { Button } from '@/shared/ui';
import { useAuthStore } from '@/entities/user/model/store';
import heroImage from '@/assets/hero.png';

const workflowItems = [
  ['01', 'Профиль', 'Роль, навыки и статус поиска команды сразу видны другим участникам.'],
  ['02', 'Команда', 'Капитан собирает состав, а приглашения проходят понятный путь согласования.'],
  ['03', 'Идея', 'Черновик можно доработать, затем вынести на голосование и попасть в топ.'],
];

const metrics = [
  ['10', 'историй MVP'],
  ['5', 'мест в команде'],
  ['1-5', 'оценка идеи'],
];

export function HomePage() {
  const navigate = useNavigate();
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated);

  const handleCreateTeam = () => {
    if (!isAuthenticated()) {
      navigate('/register', { state: { from: '/teams/new' } });
      return;
    }

    navigate('/teams/new');
  };

  const handleFindParticipant = () => {
    if (!isAuthenticated()) {
      navigate('/register', { state: { from: '/participants' } });
      return;
    }

    navigate('/participants');
  };

  const handleProposeIdea = () => {
    if (!isAuthenticated()) {
      navigate('/register', { state: { from: '/ideas' } });
      return;
    }

    navigate('/ideas');
  };

  const handleViewTeams = () => {
    if (!isAuthenticated()) {
      navigate('/register', { state: { from: '/teams' } });
      return;
    }

    navigate('/teams');
  };

  return (
    <div className="py-6 sm:py-10">
      <section className="overflow-hidden rounded-lg border border-[#10120f] bg-[#10120f] text-white shadow-[0_24px_70px_rgba(16,18,15,0.18)]">
        <div className="grid gap-0 lg:grid-cols-[1.08fr_0.92fr]">
          <div className="p-6 sm:p-10">
            <div className="mb-8 inline-flex items-center gap-2 rounded-lg border border-[#b6ff2e]/60 px-3 py-1 text-xs font-bold uppercase tracking-normal text-[#b6ff2e]">
              Школа 21 · хакатон
            </div>
            <h1 className="max-w-2xl text-4xl font-black leading-tight text-balance sm:text-5xl lg:text-6xl">
              Собери команду быстрее
            </h1>
            <p className="mt-5 max-w-xl text-lg leading-8 text-[#dfe8d8]">
              Участники, роли, приглашения и идеи в одном рабочем пространстве хакатона.
            </p>
            <div className="mt-8 grid max-w-xl gap-3 sm:grid-cols-[1.2fr_1fr]">
              <Button size="lg" onClick={handleCreateTeam} className="w-full">
                Создать команду
              </Button>
              <Button variant="secondary" size="lg" onClick={handleFindParticipant} className="w-full">
                Найти участника
              </Button>
              <button
                type="button"
                onClick={handleProposeIdea}
                className="rounded-lg border border-white/15 px-5 py-3 text-left text-sm font-semibold text-[#dfe8d8] transition-colors hover:border-[#b6ff2e] hover:bg-white/10 hover:text-[#b6ff2e] sm:col-span-2"
              >
                Предложить идею для голосования
              </button>
            </div>
            <div className="mt-5 flex flex-wrap gap-2 text-xs font-bold uppercase tracking-normal text-[#b6ff2e]">
              {['поиск команды', 'идеи', 'голосование'].map((item) => (
                <span key={item} className="rounded-lg border border-[#b6ff2e]/40 px-3 py-1">
                  {item}
                </span>
              ))}
            </div>
            <div className="mt-8 grid gap-3 sm:grid-cols-3">
              {metrics.map(([value, label]) => (
                <div key={label} className="rounded-lg border border-white/15 bg-white/5 p-4">
                  <div className="text-3xl font-black text-[#b6ff2e]">{value}</div>
                  <div className="mt-1 text-sm font-semibold text-[#dfe8d8]">{label}</div>
                </div>
              ))}
            </div>
          </div>

          <div className="border-t border-white/10 bg-white p-5 text-[#10120f] lg:border-l lg:border-t-0">
            <div className="flex items-center justify-between gap-3 border-b border-[#dce3d5] pb-4">
              <div>
                <p className="text-xs font-bold uppercase text-[#7c3cff]">live board</p>
                <h2 className="text-2xl font-black">Сборка MVP</h2>
              </div>
              <span className="rounded-lg bg-[#b6ff2e] px-3 py-1 text-sm font-black">21</span>
            </div>
            <div className="grid gap-3 py-5">
              {workflowItems.map(([number, title, text]) => (
                <div key={title} className="flex items-start gap-4 rounded-lg border border-[#dce3d5] bg-[#f9fbf6] p-4">
                  <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-[#10120f] text-sm font-black text-[#b6ff2e]">
                    {number}
                  </span>
                  <div>
                    <h3 className="font-black">{title}</h3>
                    <p className="mt-1 text-sm leading-6 text-[#5f675c]">{text}</p>
                  </div>
                </div>
              ))}
            </div>
            <img
              src={heroImage}
              alt="Абстрактный модуль цифровой платформы"
              className="mx-auto h-44 w-auto object-contain"
            />
          </div>
        </div>
      </section>

      <section className="grid gap-4 py-6 sm:grid-cols-3">
        {[
          ['Ищу тиму', 'Фильтры по роли и навыкам помогают быстро найти недостающего человека.'],
          ['Команды', 'Состав, капитан и приглашения собраны на одной странице команды.'],
          ['Идеи', 'Черновики, голосование и топ-5 показывают, что реально интересно участникам.'],
        ].map(([title, text]) => (
          <div key={title} className="field-surface rounded-lg p-5">
            <h2 className="text-xl font-black text-[#10120f]">{title}</h2>
            <p className="mt-2 text-sm leading-6 text-[#5f675c]">{text}</p>
          </div>
        ))}
      </section>

      <section className="mb-8 rounded-lg border border-[#10120f] bg-[#b6ff2e] p-5 sm:flex sm:items-center sm:justify-between sm:gap-6">
        <div>
          <h2 className="text-2xl font-black text-[#10120f]">Готов собрать команду?</h2>
          <p className="mt-1 text-sm font-semibold text-[#2f362d]">Создай команду после входа или начни с поиска участников.</p>
        </div>
        <div className="mt-4 grid gap-3 sm:mt-0 sm:flex sm:shrink-0">
          <Button onClick={handleCreateTeam} className="w-full sm:w-auto">Создать команду</Button>
          <Button variant="secondary" onClick={handleViewTeams} className="w-full sm:w-auto">Смотреть команды</Button>
        </div>
      </section>
    </div>
  );
}
