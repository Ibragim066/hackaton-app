import { useEffect, type ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import { userApi } from '@/entities/user/api/user-api';
import { useAuthStore } from '@/entities/user/model/store';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: 1,
    },
  },
});

export function Providers({ children }: { children: ReactNode }) {
  const { token, user, setUser, logout } = useAuthStore();

  useEffect(() => {
    if (!token || user) return;

    let isActive = true;

    userApi.getProfile()
      .then((profile) => {
        if (isActive) {
          setUser(profile);
        }
      })
      .catch(() => {
        if (isActive) {
          logout();
        }
      });

    return () => {
      isActive = false;
    };
  }, [logout, setUser, token, user]);

  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        {children}
      </BrowserRouter>
    </QueryClientProvider>
  );
}
