import {
  Award,
  Brain,
  BarChart3,
  BookOpenCheck,
  ClipboardCheck,
  Flag,
  FolderTree,
  Gauge,
  Globe2,
  LayoutDashboard,
  ListChecks,
  Mic,
  Map,
  Search,
  Settings,
  ShieldAlert,
  Skull,
  Trophy,
  User,
  Users,
  type LucideIcon,
} from 'lucide-react'
import type { Role } from '@/lib/api/types'

export type NavItem = {
  to: string
  label: string
  icon: LucideIcon
  /** Staff roles that see this item (admin area only). */
  roles?: Role[]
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
  { to: '/app/revision', label: 'Revision cards', icon: Brain },
  { to: '/app/tests', label: 'Tests', icon: ClipboardCheck, mobile: true },
  { to: '/app/interview', label: 'Interview Hall', icon: Mic },
  { to: '/app/achievements', label: 'Achievements', icon: Award },
  { to: '/app/leaderboards', label: 'Leaderboards', icon: Trophy },
  { to: '/app/helper', label: 'Study helper', icon: Search },
  { to: '/app/profile', label: 'Profile', icon: User, mobile: true },
]

const STAFF: Role[] = ['author', 'reviewer', 'admin']
const ADMIN: Role[] = ['admin']

export const adminNav: NavItem[] = [
  { to: '/admin', label: 'Overview', icon: Gauge, end: true, roles: STAFF },
  { to: '/admin/content', label: 'Content', icon: BookOpenCheck, roles: STAFF },
  { to: '/admin/review', label: 'Review queue', icon: Flag, roles: ['reviewer', 'admin'] },
  { to: '/admin/catalog', label: 'Exams & syllabus', icon: FolderTree, roles: ADMIN },
  { to: '/admin/reports', label: 'Reported errors', icon: ShieldAlert, roles: ADMIN },
  { to: '/admin/users', label: 'Users & invites', icon: Users, roles: ADMIN },
  { to: '/admin/analytics', label: 'Pilot analytics', icon: BarChart3, roles: ADMIN },
  { to: '/admin/settings', label: 'Game rules', icon: Settings, roles: ADMIN },
]

export const publicNav = [
  { to: '/', label: 'Home', end: true },
  { to: '/design', label: 'Design system' },
  { to: '/status', label: 'System status' },
]
