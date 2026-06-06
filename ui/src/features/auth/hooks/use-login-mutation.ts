import { useMutation } from '@tanstack/react-query'
import { authApi } from '@/lib/api/resources/auth'
import { useAuthStore } from '@/lib/stores/auth-store'
import type { LoginPayload, RegisterPayload } from '@/types/api'

function applyTokens(data: Awaited<ReturnType<typeof authApi.login>>) {
  const store = useAuthStore.getState()
  store.setTokens(data.access_token, data.refresh_token, data.access_token_expires)
  store.setMe(data.user)
}

export function useLoginMutation() {
  return useMutation({
    mutationFn: (payload: LoginPayload) => authApi.login(payload),
    onSuccess: applyTokens,
  })
}

export function useOnePassKeyLoginMutation() {
  return useMutation({
    mutationFn: () => authApi.onepasskeyLogin(),
    onSuccess: applyTokens,
  })
}

export function useRegisterMutation() {
  return useMutation({
    mutationFn: (payload: RegisterPayload) => authApi.register(payload),
    onSuccess: applyTokens,
  })
}
