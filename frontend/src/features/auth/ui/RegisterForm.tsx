import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useMutation } from '@tanstack/react-query';
import { Button, Input } from '@/shared/ui';
import { userApi } from '@/entities/user/api/user-api';
import type { CreateUserDTO } from '@/entities/user/model/types';

export function RegisterForm() {
  const navigate = useNavigate();
  const location = useLocation();
  const from = (location.state as { from?: string } | null)?.from ?? '/profile';

  const [form, setForm] = useState<CreateUserDTO>({ name: '', email: '', password: '' });
  const [error, setError] = useState('');

  const mutation = useMutation({
    mutationFn: (data: CreateUserDTO) => userApi.register(data),
    onSuccess: () => {
      navigate('/login', { state: { from } });
    },
    onError: (err) => {
      setError(err.message || 'Ошибка регистрации');
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!form.name.trim()) {
      setError('Имя обязательно');
      return;
    }
    if (form.password.length < 8) {
      setError('Пароль должен быть минимум 8 символов');
      return;
    }
    mutation.mutate(form);
  };

  return (
    <form onSubmit={handleSubmit} className="mx-auto flex w-full max-w-md flex-col gap-4">
      <h2 className="text-2xl font-bold text-center">Регистрация</h2>
      {error && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600">{error}</div>
      )}
      <Input
        label="Имя"
        value={form.name}
        onChange={(e) => setForm({ ...form, name: e.target.value })}
        required
      />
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
        {mutation.isPending ? 'Регистрация...' : 'Зарегистрироваться'}
      </Button>
      <p className="text-center text-sm text-[#5f675c]">
        Уже есть аккаунт?{' '}
        <Link to="/login" state={{ from }} className="font-semibold text-[#10120f] hover:underline">Войти</Link>
      </p>
    </form>
  );
}
