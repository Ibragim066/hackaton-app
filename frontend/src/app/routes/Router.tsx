import { Routes, Route } from 'react-router-dom';
import { Header } from '@/widgets/header/ui/Header';
import { PrivateRoute } from './PrivateRoute';

import { HomePage } from '@/pages/home/ui/HomePage';
import { LoginPage } from '@/pages/login/ui/LoginPage';
import { RegisterPage } from '@/pages/register/ui/RegisterPage';
import { ProfilePage } from '@/pages/profile/ui/ProfilePage';
import { TeamsPage } from '@/pages/teams/ui/TeamsPage';
import { TeamDetailPage } from '@/pages/team-detail/ui/TeamDetailPage';
import { CreateTeamPage } from '@/pages/team-detail/ui/CreateTeamPage';
import { IdeasPage } from '@/pages/ideas/ui/IdeasPage';
import { ParticipantsPage } from '@/pages/participants/ui/ParticipantsPage';

export function Router() {
  return (
    <div className="app-shell">
      <Header />
      <main className="app-main">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/profile" element={<PrivateRoute><ProfilePage /></PrivateRoute>} />
          <Route path="/teams" element={<TeamsPage />} />
          <Route path="/teams/new" element={<PrivateRoute><CreateTeamPage /></PrivateRoute>} />
          <Route path="/teams/:id" element={<TeamDetailPage />} />
          <Route path="/ideas" element={<IdeasPage />} />
          <Route path="/participants" element={<ParticipantsPage />} />
        </Routes>
      </main>
    </div>
  );
}
