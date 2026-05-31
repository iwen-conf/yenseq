import { useMutation } from '@tanstack/react-query'
import { aiQueryApi, type AIQueryResult } from '../api/resources/ai-query'

export function useAIQuery() {
  return useMutation<AIQueryResult, Error, { question: string; signal?: AbortSignal }>({
    mutationFn: ({ question, signal }) => aiQueryApi.ask(question, signal),
  })
}
