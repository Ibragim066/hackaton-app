import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button, Input, Select, Badge } from '@/shared/ui';
import { userApi } from '@/entities/user/api/user-api';
import { useAuthStore } from '@/entities/user/model/store';
import type { TeamRole, UpdateProfileDTO, User } from '@/entities/user/model/types';

const ROLE_OPTIONS = [
  { value: '', label: 'Не выбрана' },
  { value: 'frontend', label: 'Фронтенд' },
  { value: 'backend', label: 'Бэкенд' },
  { value: 'fullstack', label: 'Фуллстек' },
  { value: 'designer', label: 'Дизайнер' },
  { value: 'qa', label: 'QA' },
  { value: 'pm', label: 'PM' },
];

export function ProfileForm() {
  const { user, setUser } = useAuthStore();
  const queryClient = useQueryClient();

  const [name, setName] = useState(user?.name || '');
  const [bio, setBio] = useState(user?.bio || '');
  const [teamRole, setTeamRole] = useState<TeamRole | ''>(user?.team_role || '');
  const [skillInput, setSkillInput] = useState('');
  const [skills, setSkills] = useState<string[]>(user?.skills || []);
  const [lookingForTeam, setLookingForTeam] = useState(user?.looking_for_team ?? true);

  const mutation = useMutation({
    mutationFn: (data: UpdateProfileDTO) => userApi.updateProfile(data),
    onSuccess: (updatedUser: User) => {
      setUser(updatedUser);
      queryClient.invalidateQueries({ queryKey: ['participants'] });
    },
  });

  const addSkill = () => {
    const skill = skillInput.trim();
    if (skill && skills.length < 10 && !skills.includes(skill)) {
      setSkills([...skills, skill]);
      setSkillInput('');
    }
  };

  const removeSkill = (skill: string) => {
    setSkills(skills.filter((s) => s !== skill));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    mutation.mutate({
      name,
      bio,
      team_role: teamRole || null,
      skills,
      looking_for_team: lookingForTeam,
    });
  };

  if (!user) return null;

  return (
    <form onSubmit={handleSubmit} className="mx-auto flex w-full max-w-md flex-col gap-4">
      <h2 className="text-2xl font-bold">Профиль</h2>

      <Input label="Имя" value={name} onChange={(e) => setName(e.target.value)} required />

      <div className="flex flex-col gap-1">
        <label className="text-sm font-semibold text-[#2f362d]">О себе</label>
        <textarea
          value={bio}
          onChange={(e) => setBio(e.target.value)}
          className="rounded-lg border border-[#cfd8c6] bg-white px-3 py-2 text-sm text-[#10120f] focus:border-[#10120f] focus:outline-none focus:ring-2 focus:ring-[#b6ff2e]"
          rows={3}
        />
      </div>

      <Select
        label="Роль в команде"
        options={ROLE_OPTIONS}
        value={teamRole}
        onChange={(e) => setTeamRole(e.target.value as TeamRole | '')}
      />

      <div className="flex flex-col gap-1">
        <label className="text-sm font-semibold text-[#2f362d]">Навыки (до 10)</label>
        <div className="flex gap-2">
          <Input
            value={skillInput}
            onChange={(e) => setSkillInput(e.target.value)}
            placeholder="Например: React"
            onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), addSkill())}
          />
          <Button type="button" variant="secondary" onClick={addSkill} size="md">
            +
          </Button>
        </div>
        <div className="flex flex-wrap gap-1 mt-1">
          {skills.map((skill) => (
            <Badge key={skill} variant="primary">
              <span className="flex items-center gap-1">
                {skill}
                <button type="button" onClick={() => removeSkill(skill)} className="ml-1 text-[#b6ff2e] hover:text-white">×</button>
              </span>
            </Badge>
          ))}
        </div>
      </div>

      <label className="flex items-center gap-2 cursor-pointer">
        <input
          type="checkbox"
          checked={lookingForTeam}
          onChange={(e) => setLookingForTeam(e.target.checked)}
          className="h-4 w-4 rounded border-[#cfd8c6] accent-[#10120f]"
        />
        <span className="text-sm font-medium text-[#2f362d]">Ищу команду</span>
      </label>

      <Button type="submit" disabled={mutation.isPending} className="w-full">
        {mutation.isPending ? 'Сохранение...' : 'Сохранить'}
      </Button>
    </form>
  );
}
