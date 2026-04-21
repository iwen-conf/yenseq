import { useQuery } from '@tanstack/react-query'
import { authApi } from '@/lib/api/resources/auth'
import { queryKeys } from '@/lib/queries/keys'

export function useAuthOptions() {
  return useQuery({
    queryKey: queryKeys.authOptions,
    queryFn: ({ signal }) => authApi.options(signal),
    staleTime: 5 * 60_000,
    gcTime: 10 * 60_000,
  })
}
