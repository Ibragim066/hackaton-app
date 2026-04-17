import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useMutation } from '@tanstack/react-query';
import { Button, Input } from '@/shared/ui';
import { userApi } from '@/entities/user/api/user-api';
import { useAuthStore } from '@/entities/user/model/store';
import type { AuthTokenResponse, LoginDTO } from '@/entities/user/model/types';

export function LoginForm() {
  const navigate = useNavigate();
  const location = useLocation();
  const { setToken, setUser, logout } = useAuthStore();
  const from = (location.state as { from?: string } | null)?.from ?? '/';

  const [form, setForm] = useState<LoginDTO>({ email: '', password: '' });
  const [error, setError] = useState('');

  const mutation = useMutation({
    mutationFn: (data: LoginDTO) => userApi.login(data),
    onSuccess: async ({ token, access_token }: AuthTokenResponse) => {
      setToken(access_token ?? token);
      try {
        const profile = await userApi.getProfile();
        setUser(profile);
        navigate(from, { replace: true });
      } catch {
        logout();
        setError('Не удалось загрузить профиль после входа');
      }
    },
    onError: () => {
      setError('Неверный email или пароль');
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    mutation.mutate(form);
  };

  return (
    <form onSubmit={handleSubmit} className="mx-auto flex w-full max-w-md flex-col gap-4">
      <h2 className="text-2xl font-bold text-center">Вход</h2>
      {error && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600">{error}</div>
      )}
      <Input
        label="Email"
        type="email"
        value={form.email}
        onChange={(e) => setForm({ ...form, email: e.target.value })}
        required
      />
      <Input
        label="Пароль"
        type="password"
        value={form.password}
        onChange={(e) => setForm({ ...form, password: e.target.value })}
        required
        minLength={8}
      />
      <Button type="submit" disabled={mutation.isPending} className="w-full">
        {mutation.isPending ? 'Входим...' : 'Войти'}
      </Button>
      <p className="text-center text-sm text-[#5f675c]">
        Нет аккаунта?{' '}
        <Link to="/register" state={{ from }} className="font-semibold text-[#10120f] hover:underline">Зарегистрироваться</Link>
      </p>
    </form>
  );
}
