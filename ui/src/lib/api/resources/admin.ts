import type { AxiosRequestConfig } from 'axios'

import { api } from '../client'
import { unwrap, type Envelope } from '../envelope'
import type {
  AIModelList,
  AISettings,
  AdminConsoleSettings,
  AuditLog,
  ListEnvelope,
  NexusActivationPayload,
  NexusActivationSettings,
  NexusActivationStatus,
  OnePassKeySettings,
  User,
  UserCreatePayload,
  UserPasswordPayload,
  UserRolePayload,
  UserStatusPayload,
} from '@/types/api'

interface UserListQuery {
  keyword?: string
  limit?: number
}

interface AuditLogListQuery {
  doc_type?: string
  doc_id?: string
  actor_id?: string
  limit?: number
}

function config(params?: object, signal?: AbortSignal): AxiosRequestConfig {
  const cfg: AxiosRequestConfig = {}
  if (signal) cfg.signal = signal
  if (params) {
    const filtered = Object.fromEntries(
      Object.entries(params).filter(([, value]) => value !== undefined && value !== ''),
    )
    if (Object.keys(filtered).length > 0) cfg.params = filtered
  }
  return cfg
}

export const usersAdminApi = {
  list: async (query?: UserListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<User>>>('/users', config(query, signal))
    return unwrap(res.data).items
  },
  create: async (payload: UserCreatePayload) => {
    const res = await api.post<Envelope<User>>('/users', payload)
    return unwrap(res.data)
  },
  updateRole: async (id: string, payload: UserRolePayload) => {
    const res = await api.patch<Envelope<User>>(`/users/${encodeURIComponent(id)}/role`, payload)
    return unwrap(res.data)
  },
  updateStatus: async (id: string, payload: UserStatusPayload) => {
    const res = await api.patch<Envelope<User>>(`/users/${encodeURIComponent(id)}/status`, payload)
    return unwrap(res.data)
  },
  resetPassword: async (id: string, payload: UserPasswordPayload) => {
    const res = await api.patch<Envelope<User>>(`/users/${encodeURIComponent(id)}/password`, payload)
    return unwrap(res.data)
  },
}

export const adminConsoleApi = {
  get: async (signal?: AbortSignal) => {
    const res = await api.get<Envelope<AdminConsoleSettings>>('/admin-console', config(undefined, signal))
    return unwrap(res.data)
  },
  update: async (payload: AdminConsoleSettings) => {
    const res = await api.patch<Envelope<AdminConsoleSettings>>('/admin-console', payload)
    return unwrap(res.data)
  },
  getAISettings: async (signal?: AbortSignal) => {
    const res = await api.get<Envelope<AISettings>>('/admin-console/ai-settings', config(undefined, signal))
    return unwrap(res.data)
  },
  updateAISettings: async (payload: AISettings) => {
    const res = await api.patch<Envelope<AISettings>>('/admin-console/ai-settings', payload)
    return unwrap(res.data)
  },
  listAIModels: async (payload: Pick<AISettings, 'protocol' | 'base_url' | 'api_key' | 'model'>) => {
    const res = await api.post<Envelope<AIModelList>>('/admin-console/ai-settings/models', payload)
    return unwrap(res.data)
  },
  getOnePassKeySettings: async (signal?: AbortSignal) => {
    const res = await api.get<Envelope<OnePassKeySettings>>(
      '/admin-console/onepasskey-settings',
      config(undefined, signal),
    )
    return unwrap(res.data)
  },
  updateOnePassKeySettings: async (payload: OnePassKeySettings) => {
    const res = await api.patch<Envelope<OnePassKeySettings>>('/admin-console/onepasskey-settings', payload)
    return unwrap(res.data)
  },
  getActivation: async (signal?: AbortSignal) => {
    const res = await api.get<Envelope<NexusActivationStatus>>('/admin-console/activation', config(undefined, signal))
    return unwrap(res.data)
  },
  activateNexus: async (payload: NexusActivationPayload) => {
    const res = await api.post<Envelope<NexusActivationStatus>>('/admin-console/activation', payload)
    return unwrap(res.data)
  },
  updateActivationSettings: async (payload: NexusActivationSettings) => {
    const res = await api.patch<Envelope<NexusActivationStatus>>('/admin-console/activation/settings', payload)
    return unwrap(res.data)
  },
  checkActivation: async () => {
    const res = await api.post<Envelope<NexusActivationStatus>>('/admin-console/activation/check')
    return unwrap(res.data)
  },
}

export const auditLogsApi = {
  list: async (query?: AuditLogListQuery, signal?: AbortSignal) => {
    const res = await api.get<Envelope<ListEnvelope<AuditLog>>>('/audit-logs', config(query, signal))
    return unwrap(res.data).items
  },
}

export type { AuditLogListQuery, UserListQuery }
