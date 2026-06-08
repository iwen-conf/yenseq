import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  adminConsoleApi,
  auditLogsApi,
  usersAdminApi,
  type AuditLogListQuery,
  type UserListQuery,
} from '@/lib/api/resources/admin'
import type {
  AISettings,
  AdminConsoleSettings,
  NexusActivationPayload,
  NexusActivationSettings,
  OnePassKeySettings,
  UserCreatePayload,
  UserPasswordPayload,
  UserRolePayload,
  UserStatusPayload,
} from '@/types/api'

export function useUsersAdminQuery(query?: UserListQuery) {
  return useQuery({
    queryKey: ['admin', 'users', query],
    queryFn: ({ signal }) => usersAdminApi.list(query, signal),
  })
}

export function useCreateAdminUser() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload: UserCreatePayload) => usersAdminApi.create(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'users'] })
      qc.invalidateQueries({ queryKey: ['admin', 'audit-logs'] })
    },
  })
}

export function useUpdateAdminUserRole() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UserRolePayload }) =>
      usersAdminApi.updateRole(id, payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'users'] })
      qc.invalidateQueries({ queryKey: ['admin', 'audit-logs'] })
    },
  })
}

export function useUpdateAdminUserStatus() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UserStatusPayload }) =>
      usersAdminApi.updateStatus(id, payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'users'] })
      qc.invalidateQueries({ queryKey: ['admin', 'audit-logs'] })
    },
  })
}

export function useResetAdminUserPassword() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UserPasswordPayload }) =>
      usersAdminApi.resetPassword(id, payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'users'] })
      qc.invalidateQueries({ queryKey: ['admin', 'audit-logs'] })
    },
  })
}

export function useAdminConsoleQuery() {
  return useQuery({
    queryKey: ['admin', 'console'],
    queryFn: ({ signal }) => adminConsoleApi.get(signal),
  })
}

export function useUpdateAdminConsole() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload: AdminConsoleSettings) => adminConsoleApi.update(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'console'] })
      qc.invalidateQueries({ queryKey: ['admin', 'audit-logs'] })
      qc.invalidateQueries({ queryKey: ['auth', 'me'] })
    },
  })
}

export function useAISettingsQuery() {
  return useQuery({
    queryKey: ['admin', 'ai-settings'],
    queryFn: ({ signal }) => adminConsoleApi.getAISettings(signal),
  })
}

export function useUpdateAISettings() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload: AISettings) => adminConsoleApi.updateAISettings(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'ai-settings'] })
    },
  })
}

export function useListAIModels() {
  return useMutation({
    mutationFn: (payload: Pick<AISettings, 'protocol' | 'base_url' | 'api_key' | 'model'>) =>
      adminConsoleApi.listAIModels(payload),
  })
}

export function useOnePassKeySettingsQuery() {
  return useQuery({
    queryKey: ['admin', 'onepasskey-settings'],
    queryFn: ({ signal }) => adminConsoleApi.getOnePassKeySettings(signal),
  })
}

export function useUpdateOnePassKeySettings() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload: OnePassKeySettings) => adminConsoleApi.updateOnePassKeySettings(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'onepasskey-settings'] })
      qc.invalidateQueries({ queryKey: ['auth', 'options'] })
    },
  })
}

export function useNexusActivationQuery() {
  return useQuery({
    queryKey: ['admin', 'nexus-activation'],
    queryFn: ({ signal }) => adminConsoleApi.getActivation(signal),
  })
}

export function useActivateNexus() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload: NexusActivationPayload) => adminConsoleApi.activateNexus(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'nexus-activation'] })
    },
  })
}

export function useUpdateNexusActivationSettings() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (payload: NexusActivationSettings) => adminConsoleApi.updateActivationSettings(payload),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'nexus-activation'] })
    },
  })
}

export function useCheckNexusActivation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => adminConsoleApi.checkActivation(),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['admin', 'nexus-activation'] })
    },
  })
}

export function useAuditLogsQuery(query?: AuditLogListQuery) {
  return useQuery({
    queryKey: ['admin', 'audit-logs', query],
    queryFn: ({ signal }) => auditLogsApi.list(query, signal),
  })
}
