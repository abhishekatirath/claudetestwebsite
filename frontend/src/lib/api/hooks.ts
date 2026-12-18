import { useQuery } from '@tanstack/react-query'
import { useAuth } from '@/features/auth/authContext'
import { apiGet } from './client'
import type { Exam, ExamDetail, List, Progress, SubjectMap, SubjectSummary, TopicDetail } from './types'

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
