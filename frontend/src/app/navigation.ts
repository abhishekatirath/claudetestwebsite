import {
  Award,
  BarChart3,
  BookOpenCheck,
  ClipboardCheck,
  Flag,
  FolderTree,
  Gauge,
  Globe2,
  LayoutDashboard,
  ListChecks,
  Map,
  Settings,
  ShieldAlert,
  Skull,
  Trophy,
  User,
  Users,
  type LucideIcon,
} from 'lucide-react'

export type NavItem = {
  to: string
  label: string
  icon: LucideIcon
  /** Shown in the phone bottom bar (max 5 items). */
  mobile?: boolean
  /** Match only the exact path (for index pages like /app). */
  end?: boolean
}

/** Default subject for the MVP; becomes the student's chosen subject after onboarding. */
export const DEFAULT_SUBJECT = 'geotechnical-engineering'

export const studentNav: NavItem[] = [
  { to: '/app', label: 'Dashboard', icon: LayoutDashboard, mobile: true, end: true },
  { to: '/app/world', label: 'World', icon: Globe2, mobile: true },
  { to: `/app/map/${DEFAULT_SUBJECT}`, label: 'Learn', icon: Map },
  { to: '/app/missions', label: 'Daily Missions', icon: ListChecks, mobile: true },
  { to: '/app/mistakes', label: 'Mistake Library', icon: Skull },
  { to: '/app/tests', label: 'Tests', icon: ClipboardCheck, mobile: true },
  { to: '/app/achievements', label: 'Achievements', icon: Award },
  { to: '/app/leaderboards', label: 'Leaderboards', icon: Trophy },
  { to: '/app/profile', label: 'Profile', icon: User, mobile: true },
]

export const adminNav: NavItem[] = [
  { to: '/admin', label: 'Overview', icon: Gauge, end: true },
  { to: '/admin/content', label: 'Content', icon: BookOpenCheck },
  { to: '/admin/review', label: 'Review queue', icon: Flag },
  { to: '/admin/catalog', label: 'Exams & syllabus', icon: FolderTree },
  { to: '/admin/reports', label: 'Reported errors', icon: ShieldAlert },
  { to: '/admin/users', label: 'Users & roles', icon: Users },
  { to: '/admin/analytics', label: 'Analytics', icon: BarChart3 },
  { to: '/admin/settings', label: 'Game rules', icon: Settings },
]

export const publicNav = [
  { to: '/', label: 'Home', end: true },
  { to: '/design', label: 'Design system' },
  { to: '/status', label: 'System status' },
]
