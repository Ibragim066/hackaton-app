import { Link, useNavigate } from 'react-router-dom';
import { useAuthStore } from '@/entities/user/model/store';
import { userApi } from '@/entities/user/api/user-api';
import { Button } from '@/shared/ui';

export function Header() {
  const { user, logout, isAuthenticated } = useAuthStore();
  const navigate = useNavigate();

  const handleLogout = () => {
    void userApi.logout().catch(() => undefined);
    logout();
    navigate('/');
  };

  return (
    <header className="sticky top-0 z-50 border-b border-[#252a22] bg-[#10120f]/95 text-white backdrop-blur">
      <div className="mx-auto flex w-[min(1180px,calc(100%-24px))] flex-col gap-3 py-3 sm:w-[min(1180px,calc(100%-32px))] lg:h-16 lg:flex-row lg:items-center lg:justify-between lg:gap-4 lg:py-0">
        <div className="flex items-center justify-between gap-3">
          <Link to="/" className="flex min-w-0 items-center gap-3">
            <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-[#b6ff2e] bg-[#b6ff2e] text-sm font-black text-[#10120f]">
              21
            </span>
            <span className="flex min-w-0 flex-col leading-none">
              <span className="text-base font-black tracking-normal text-white">HackHub</span>
              <span className="mt-1 text-[11px] font-semibold uppercase tracking-normal text-[#b6ff2e]">team console</span>
            </span>
          </Link>

          {isAuthenticated() ? (
            <Button variant="secondary" size="sm" onClick={handleLogout} className="shrink-0 lg:hidden">
              Выйти
            </Button>
          ) : (
            <Link to="/register" className="shrink-0 lg:hidden">
              <Button size="sm">Регистрация</Button>
            </Link>
          )}
        </div>

        <nav className="flex min-w-0 items-center gap-2 overflow-x-auto pb-1 lg:overflow-visible lg:pb-0">
          {isAuthenticated() ? (
            <>
              <Link to="/participants" className="shrink-0 rounded-lg px-2 py-1.5 text-sm font-semibold text-[#dfe8d8] hover:bg-white/10 hover:text-[#b6ff2e]">
                Ищу тиму
              </Link>
              <Link to="/teams" className="shrink-0 rounded-lg px-2 py-1.5 text-sm font-semibold text-[#dfe8d8] hover:bg-white/10 hover:text-[#b6ff2e]">
                Команды
              </Link>
              <Link to="/ideas" className="shrink-0 rounded-lg px-2 py-1.5 text-sm font-semibold text-[#dfe8d8] hover:bg-white/10 hover:text-[#b6ff2e]">
                Идеи
              </Link>
              <Link to="/profile" className="shrink-0 rounded-lg px-2 py-1.5 text-sm font-semibold text-[#dfe8d8] hover:bg-white/10 hover:text-[#b6ff2e] lg:hidden">
                Профиль
              </Link>
              <div className="hidden shrink-0 items-center gap-3 lg:flex">
              <Link to="/profile" className="rounded-lg border border-white/15 px-3 py-1.5 text-sm font-semibold text-white hover:border-[#b6ff2e]">
                {user?.name || 'Профиль'}
              </Link>
              <Button variant="secondary" size="sm" onClick={handleLogout}>
                Выйти
              </Button>
              </div>
            </>
          ) : (
            <>
              <Link to="/login" className="shrink-0 rounded-lg px-2 py-1.5 text-sm font-semibold text-[#dfe8d8] hover:bg-white/10 hover:text-[#b6ff2e] lg:hidden">
                Войти
              </Link>
              <div className="hidden shrink-0 items-center gap-2 lg:flex">
                <Link to="/login">
                  <Button variant="secondary" size="sm">Войти</Button>
                </Link>
                <Link to="/register">
                  <Button size="sm">Регистрация</Button>
                </Link>
              </div>
            </>
          )}
        </nav>
      </div>
    </header>
  );
}
