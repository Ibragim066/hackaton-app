import { LoginForm } from '@/features/auth/ui/LoginForm';

export function LoginPage() {
  return (
    <div className="min-h-[calc(100vh-3.5rem)] flex items-center justify-center px-4">
      <LoginForm />
    </div>
  );
}