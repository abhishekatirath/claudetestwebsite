import type { RouteObject } from 'react-router'
import { AdminLayout } from '@/components/layout/AdminLayout'
import { AppLayout } from '@/components/layout/AppLayout'
import { PublicLayout } from '@/components/layout/PublicLayout'
import { DesignSystemPage } from '@/features/design/DesignSystemPage'
import { HomePage } from '@/features/marketing/HomePage'
import { ComingSoonPage } from '@/features/system/ComingSoonPage'
import { NotFoundPage } from '@/features/system/NotFoundPage'
import { StatusPage } from '@/features/system/StatusPage'

const soon = (title: string, description: string, day: number) => (
  <ComingSoonPage title={title} description={description} day={day} />
)

/**
 * Every planned screen (docs/06-application-modules.md). Placeholders are
 * replaced on the day each screen is built. Login protection arrives with
 * authentication (Days 9 and 15); admin role checks on Day 46.
 */
export const routes: RouteObject[] = [
  {
    element: <PublicLayout />,
    children: [
      { path: '/', element: <HomePage /> },
      { path: '/status', element: <StatusPage /> },
      { path: '/design', element: <DesignSystemPage /> },
      { path: '/register', element: soon('Create your account', 'Sign up to start your preparation.', 15) },
      { path: '/login', element: soon('Log in', 'Welcome back.', 15) },
      { path: '/onboarding/*', element: soon('Set up your preparation', 'Choose your exam, level and study time.', 17) },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
  {
    path: '/app',
    element: <AppLayout />,
    children: [
      { index: true, element: soon('Dashboard', "Today's missions, progress and where to continue.", 16) },
      { path: 'map/:subjectId', element: soon('Subject map', 'Chapters are regions; topics are missions.', 19) },
      { path: 'topics/:topicId', element: soon('Topic', 'Lessons, practice and the topic test.', 20) },
      { path: 'lessons/:lessonId', element: soon('Lesson', 'Structured lesson with formulas and checks.', 22) },
      { path: 'practice/:topicId', element: soon('Practice', 'One question at a time with explanations.', 23) },
      { path: 'tests', element: soon('Tests', 'Topic tests, sectional tests and mock tests.', 37) },
      { path: 'attempts/:attemptId', element: soon('Timed test', 'GATE-style test interface.', 27) },
      { path: 'attempts/:attemptId/result', element: soon('Test result', 'Score, accuracy and solutions.', 29) },
      { path: 'missions', element: soon('Daily Missions', 'Missions chosen from your weak topics and revisions.', 35) },
      { path: 'mistakes', element: soon('Mistake Library', 'Defeat each mistake by solving follow-up questions.', 41) },
      { path: 'achievements', element: soon('Achievements', 'Badges and milestones you have earned.', 34) },
      { path: 'leaderboards', element: soon('Leaderboards', 'Weekly accuracy, improvement and consistency rankings.', 70) },
      { path: 'profile', element: soon('Profile', 'Your exam, study time and account settings.', 18) },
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
