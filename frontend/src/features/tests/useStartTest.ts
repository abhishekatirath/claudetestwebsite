import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { apiSend } from '@/lib/api/client'
import type { Attempt } from '@/lib/api/types'

/** Starts (or resumes) a topic test or a region boss, then opens it. */
export function useStartTest() {
  const navigate = useNavigate()
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (target: { topicId: string } | { chapterId: string }) =>
      'topicId' in target
        ? apiSend<Attempt>('POST', `/topics/${target.topicId}/tests`)
        : apiSend<Attempt>('POST', `/chapters/${target.chapterId}/boss`),
    onSuccess: (a) => {
      qc.setQueryData(['attempt', a.id], a)
      navigate(`/app/attempts/${a.id}`)
    },
  })
}
