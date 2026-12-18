import type { RouteObject } from 'react-router'
import { HomePage } from '@/features/marketing/HomePage'
import { NotFoundPage } from '@/features/system/NotFoundPage'
import { StatusPage } from '@/features/system/StatusPage'

/** All page routes. Feature routes from docs/06-application-modules.md are added day by day. */
export const routes: RouteObject[] = [
  { path: '/', element: <HomePage /> },
  { path: '/status', element: <StatusPage /> },
  { path: '*', element: <NotFoundPage /> },
]
