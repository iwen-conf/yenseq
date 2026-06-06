import { useMutation, useQueryClient } from '@tanstack/react-query'

import { conversationsApi } from '@/lib/api/resources/conversations'
import { documentQueryKeys } from '@/lib/queries/documents'

export function useCreateConversationMutation() {
  return useMutation({
    mutationFn: () => conversationsApi.create(),
  })
}

export function useSendConversationMessageMutation() {
  return useMutation({
    mutationFn: ({ conversationId, text }: { conversationId: string; text: string }) =>
      conversationsApi.sendMessage(conversationId, text),
  })
}

export function useCommitConversationMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (conversationId: string) => conversationsApi.commit(conversationId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: documentQueryKeys.all })
      queryClient.invalidateQueries({ queryKey: ['workflow'] })
    },
  })
}

export function useCancelConversationMutation() {
  return useMutation({
    mutationFn: (conversationId: string) => conversationsApi.cancel(conversationId),
  })
}
