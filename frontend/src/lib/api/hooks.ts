import { useQuery } from '@tanstack/react-query'
import { useAuth } from '@/features/auth/authContext'
import { apiGet } from './client'
import type {
  Attempt,
  BadgeView,
  BossDefeat,
  Exam,
  ExamDetail,
  List,
  Mission,
  Progress,
  Stats,
  SubjectMap,
  SubjectSummary,
  TestResult,
  TopicDetail,
  XPEntry,
} from './types'

/** Active exams, plus "coming soon" ones when asked. */
export function useExams(includeComingSoon = false) {
  return useQuery({
    queryKey: ['exams', includeComingSoon],
    queryFn: () => apiGet<List<Exam>>(`/exams${includeComingSoon ? '?include=coming-soon' : ''}`),
    staleTime: 5 * 60_000,
  })
}

export function useExamDetail(slug: string | undefined) {
  return useQuery({
    queryKey: ['exam', slug],
    queryFn: () => apiGet<ExamDetail>(`/exams/${slug}`),
    enabled: Boolean(slug),
    staleTime: 5 * 60_000,
  })
}

/** The exam the signed-in student chose during onboarding. */
export function useMyExam() {
  const { profile } = useAuth()
  const exams = useExams()
  const exam = exams.data?.items.find((e) => e.id === profile?.examId) ?? null
  return { exam, isPending: exams.isPending, error: exams.error }
}

export function useExamSubjects(slug: string | undefined) {
  return useQuery({
    queryKey: ['exam-subjects', slug],
    queryFn: () => apiGet<List<SubjectSummary>>(`/exams/${slug}/subjects`),
    enabled: Boolean(slug),
    staleTime: 5 * 60_000,
  })
}

export function useSubjectMap(slug: string | undefined) {
  return useQuery({
    queryKey: ['subject-map', slug],
    queryFn: () => apiGet<SubjectMap>(`/subjects/${slug}`),
    enabled: Boolean(slug),
  })
}

export function useTopic(id: string | undefined) {
  return useQuery({
    queryKey: ['topic', id],
    queryFn: () => apiGet<TopicDetail>(`/topics/${id}`),
    enabled: Boolean(id),
  })
}

export function useProgress() {
  const { status } = useAuth()
  return useQuery({
    queryKey: ['progress'],
    queryFn: () => apiGet<Progress>('/me/progress'),
    enabled: status === 'signedIn',
  })
}

export function useMissions() {
  return useQuery({ queryKey: ['missions'], queryFn: () => apiGet<{ date: string; items: Mission[] }>('/me/missions') })
}

export function useBadges() {
  return useQuery({ queryKey: ['badges'], queryFn: () => apiGet<List<BadgeView>>('/me/badges') })
}

export function useXPHistory() {
  return useQuery({ queryKey: ['xp'], queryFn: () => apiGet<List<XPEntry>>('/me/xp') })
}

export function useStats(subject: string | undefined) {
  return useQuery({
    queryKey: ['stats', subject],
    queryFn: () => apiGet<Stats>(`/me/stats?subject=${encodeURIComponent(subject ?? '')}`),
    enabled: Boolean(subject),
  })
}

export function useBosses() {
  return useQuery({ queryKey: ['bosses'], queryFn: () => apiGet<List<BossDefeat>>('/me/bosses') })
}

export function useAttempt(id: string | undefined) {
  return useQuery({
    queryKey: ['attempt', id],
    queryFn: () => apiGet<Attempt>(`/attempts/${id}`),
    enabled: Boolean(id),
    refetchOnWindowFocus: false,
  })
}

export function useResult(id: string | undefined) {
  return useQuery({
    queryKey: ['result', id],
    queryFn: () => apiGet<TestResult>(`/attempts/${id}/result`),
    enabled: Boolean(id),
    retry: false,
  })
}
