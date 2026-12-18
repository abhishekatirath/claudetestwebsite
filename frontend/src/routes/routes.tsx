import { Outlet, type RouteObject } from 'react-router'
import { AdminLayout } from '@/components/layout/AdminLayout'
import { AppLayout } from '@/components/layout/AppLayout'
import { PublicLayout } from '@/components/layout/PublicLayout'
import { LoginPage, RegisterPage } from '@/features/auth/AuthPages'
import { RequireAuth } from '@/features/auth/RequireAuth'
import { DashboardPage } from '@/features/dashboard/DashboardPage'
import { DesignSystemPage } from '@/features/design/DesignSystemPage'
import { SubjectMapPage } from '@/features/learn/SubjectMapPage'
import { TopicPage } from '@/features/learn/TopicPage'
import { ExamStep, LevelStep, OnboardingIndex } from '@/features/onboarding/OnboardingPages'
import { ProfilePage } from '@/features/profile/ProfilePage'
import { HomePage } from '@/features/marketing/HomePage'
import { ComingSoonPage } from '@/features/system/ComingSoonPage'
import { NotFoundPage } from '@/features/system/NotFoundPage'
import { StatusPage } from '@/features/system/StatusPage'

const soon = (title: string, description: string, day: number) => (
  <ComingSoonPage title={title} description={description} day={day} />
)

/**
 * Every planned screen (docs/06-application-modules.md). Placeholders are
 * replaced on the day each screen is built. The student area needs a login
 * and a finished setup (Days 15-18); admin role checks arrive on Day 46.
 */
export const routes: RouteObject[] = [
  {
    element: <PublicLayout />,
    children: [
      { path: '/', element: <HomePage /> },
      { path: '/status', element: <StatusPage /> },
      { path: '/design', element: <DesignSystemPage /> },
      { path: '/register', element: <RegisterPage /> },
      { path: '/login', element: <LoginPage /> },
      {
        path: '/onboarding',
        element: (
          <RequireAuth>
            <Outlet />
          </RequireAuth>
        ),
        children: [
          { index: true, element: <OnboardingIndex /> },
          { path: 'exam', element: <ExamStep /> },
          { path: 'level', element: <LevelStep /> },
        ],
      },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
  {
    path: '/app',
    element: (
      <RequireAuth requireOnboarding>
        <AppLayout />
      </RequireAuth>
    ),
    children: [
      { index: true, element: <DashboardPage /> },
      { path: 'map/:subjectSlug', element: <SubjectMapPage /> },
      { path: 'topics/:topicId', element: <TopicPage /> },
      { path: 'lessons/:lessonId', element: soon('Lesson', 'Structured lesson with formulas and checks.', 22) },
      { path: 'practice/:topicId', element: soon('Practice', 'One question at a time with explanations.', 23) },
      { path: 'tests', element: soon('Tests', 'Topic tests, sectional tests and mock tests.', 37) },
      { path: 'attempts/:attemptId', element: soon('Timed test', 'GATE-style test interface.', 27) },
      { path: 'attempts/:attemptId/result', element: soon('Test result', 'Score, accuracy and solutions.', 29) },
      { path: 'missions', element: soon('Daily Missions', 'Missions chosen from your weak topics and revisions.', 36) },
      { path: 'mistakes', element: soon('Mistake Library', 'Defeat each mistake by solving follow-up questions.', 42) },
      { path: 'achievements', element: soon('Achievements', 'Badges and milestones you have earned.', 32) },
      { path: 'leaderboards', element: soon('Leaderboards', 'Weekly accuracy, improvement and consistency rankings.', 70) },
      { path: 'profile', element: <ProfilePage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
  {
    path: '/admin',
    element: <AdminLayout />,
    children: [
      { index: true, element: soon('Admin overview', 'Content status, reports and active students.', 46) },
      { path: 'content/*', element: soon('Content', 'Lessons and questions.', 48) },
      { path: 'review', element: soon('Review queue', 'Approve or request changes to content.', 51) },
      { path: 'catalog/*', element: soon('Exams & syllabus', 'Exams, levels, subjects, chapters and topics.', 47) },
      { path: 'reports', element: soon('Reported errors', 'Problems students reported in questions.', 68) },
      { path: 'users', element: soon('Users & roles', 'Manage staff roles.', 46) },
      { path: 'analytics', element: soon('Analytics', 'Usage and learning metrics.', 64) },
      { path: 'settings', element: soon('Game rules', 'XP rules, levels, badges and mastery thresholds.', 45) },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]
