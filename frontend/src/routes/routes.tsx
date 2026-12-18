import { Navigate, Outlet, type RouteObject } from 'react-router'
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
import { HelperPage } from '@/features/helper/HelperPage'
import { LeaderboardsPage } from '@/features/leaderboard/LeaderboardsPage'
import { ExamStep, LevelStep, OnboardingIndex } from '@/features/onboarding/OnboardingPages'
import { ProfilePage } from '@/features/profile/ProfilePage'
import { HomePage } from '@/features/marketing/HomePage'
import { PrivacyPage, TermsPage } from '@/features/marketing/LegalPages'
import { NotFoundPage } from '@/features/system/NotFoundPage'
import { StatusPage } from '@/features/system/StatusPage'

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
      { path: '/privacy', element: <PrivacyPage /> },
      { path: '/terms', element: <TermsPage /> },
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
      { path: 'mistakes', lazy: async () => ({ Component: (await import('@/features/mistakes/MistakesPage')).MistakesPage }) },
      { path: 'mistakes/:mistakeId', lazy: async () => ({ Component: (await import('@/features/mistakes/MistakesPage')).MistakeDetailPage }) },
      { path: 'revision', lazy: async () => ({ Component: (await import('@/features/revision/RevisionPage')).RevisionPage }) },
      { path: 'interview', lazy: async () => ({ Component: (await import('@/features/interview/InterviewPage')).InterviewPage }) },
      { path: 'helper', element: <HelperPage /> },
      { path: 'achievements', element: <AchievementsPage /> },
      { path: 'leaderboards', element: <LeaderboardsPage /> },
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
      { index: true, lazy: async () => ({ Component: (await import('@/features/admin/ManagePages')).OverviewPage }) },
      { path: 'content', element: <Navigate to="/admin/content/questions" replace /> },
      { path: 'content/:kind', lazy: async () => ({ Component: (await import('@/features/admin/ContentPages')).ContentListPage }) },
      { path: 'content/:kind/:id', lazy: async () => ({ Component: (await import('@/features/admin/ContentPages')).ContentEditPage }) },
      { path: 'import', lazy: async () => ({ Component: (await import('@/features/admin/ManagePages')).ImportPage }) },
      { path: 'review', lazy: async () => ({ Component: (await import('@/features/admin/ReviewPages')).ReviewQueuePage }) },
      { path: 'review/:type/:id', lazy: async () => ({ Component: (await import('@/features/admin/ReviewPages')).ReviewItemPage }) },
      { path: 'catalog', lazy: async () => ({ Component: (await import('@/features/admin/ManagePages')).CatalogPage }) },
      { path: 'reports', lazy: async () => ({ Component: (await import('@/features/admin/ManagePages')).ReportsPage }) },
      { path: 'users', lazy: async () => ({ Component: (await import('@/features/admin/ManagePages')).UsersPage }) },
      { path: 'analytics', lazy: async () => ({ Component: (await import('@/features/admin/ManagePages')).AnalyticsPage }) },
      { path: 'settings', lazy: async () => ({ Component: (await import('@/features/admin/ManagePages')).SettingsPage }) },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]
