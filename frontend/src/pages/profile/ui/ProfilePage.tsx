import { useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import { ProfileForm } from '@/features/profile/ui/ProfileForm';
import { IncomingInvites } from '@/features/teams/ui/IncomingInvites';
import { userApi } from '@/entities/user/api/user-api';
import { useAuthStore } from '@/entities/user/model/store';
import { Button, Spinner } from '@/shared/ui';

export function ProfilePage() {
  const { token, user, setUser, logout } = useAuthStore();

  const {
    data: profile,
    isLoading,
    isError,
  } = useQuery({
    queryKey: ['profile', 'me'],
    queryFn: userApi.getProfile,
    enabled: !!token && !user,
    retry: 1,
  });

  useEffect(() => {
    if (profile) {
      setUser(profile);
    }
  }, [profile, setUser]);

  if (!user && isLoading) {
    return (
      <div className="flex min-h-[calc(100vh-4rem)] items-center justify-center">
        <div className="flex flex-col items-center gap-3 rounded-lg border border-[#dce3d5] bg-white p-6">
          <Spinner />
          <p className="text-sm font-semibold text-[#5f675c]">Загружаем профиль...</p>
        </div>
      </div>
    );
  }

  if (!user && isError) {
    return (
      <div className="mx-auto max-w-md py-12 text-center">
        <div className="rounded-lg border border-red-200 bg-red-50 p-5">
          <h1 className="text-xl font-black text-[#10120f]">Профиль не загрузился</h1>
          <p className="mt-2 text-sm leading-6 text-red-700">
            Сессия могла устареть. Войдите заново, чтобы открыть профиль.
          </p>
          <Button className="mt-4" variant="danger" onClick={logout}>
            Выйти
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div className="py-8">
      <IncomingInvites />
      <ProfileForm />
    </div>
  );
}
