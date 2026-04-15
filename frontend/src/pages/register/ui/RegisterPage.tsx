import { RegisterForm } from '@/features/auth/ui/RegisterForm';

export function RegisterPage() {
  return (
    <div className="min-h-[calc(100vh-3.5rem)] flex items-center justify-center px-4">
      <RegisterForm />
    </div>
  );
}