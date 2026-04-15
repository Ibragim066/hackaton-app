import { Providers } from '@/app/providers/Providers';
import { Router } from '@/app/routes/Router';

export function App() {
  return (
    <Providers>
      <Router />
    </Providers>
  );
}

