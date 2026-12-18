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
import { TestsPage } from '@/features/tests/TestsPage'
import { MissionsPage } from '@/features/game/MissionsPage'
import { AchievementsPage } from '@/features/game/AchievementsPage'
import { WorldRoute } from '@/features/world/WorldRoute'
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
      { path: 'world', element: <WorldRoute /> },
      // Pages that render formulas load the Markdown/KaTeX code on demand.
      { path: 'lessons/:lessonId', lazy: async () => ({ Component: (await import('@/features/learn/LessonPage')).LessonPage }) },
      { path: 'practice/:topicId', lazy: async () => ({ Component: (await import('@/features/practice/PracticePage')).PracticePage }) },
      { path: 'tests', element: <TestsPage /> },
      { path: 'attempts/:attemptId/result', lazy: async () => ({ Component: (await import('@/features/tests/ResultPage')).ResultPage }) },
      { path: 'missions', element: <MissionsPage /> },
      { path: 'mistakes', element: soon('Mistake Library', 'Defeat each mistake by solving follow-up questions.', 42) },
      { path: 'achievements', element: <AchievementsPage /> },
      { path: 'leaderboards', element: soon('Leaderboards', 'Weekly accuracy, improvement and consistency rankings.', 70) },
      { path: 'profile', element: <ProfilePage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
  {
    // The timed test runs full screen, without the app navigation.
    path: '/app/attempts/:attemptId',
    element: (
      <RequireAuth requireOnboarding>
        <Outlet />
      </RequireAuth>
    ),
    children: [{ index: true, lazy: async () => ({ Component: (await import('@/features/tests/AttemptPage')).AttemptPage }) }],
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
