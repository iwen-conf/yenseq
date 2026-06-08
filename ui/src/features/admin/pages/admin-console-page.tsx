import { useEffect, useMemo, useState } from 'react'
import {
  BotIcon,
  FingerprintIcon,
  KeyRoundIcon,
  RefreshCwIcon,
  SaveIcon,
  Settings2Icon,
  ShieldCheckIcon,
  WandSparklesIcon,
} from 'lucide-react'
import { toast } from 'sonner'

import { EmptyState } from '@/components/feedback/empty-state'
import { ErrorState } from '@/components/feedback/error-state'
import { PageHeader } from '@/components/layout/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { getErrorMessage } from '@/lib/api/envelope'
import {
  useAISettingsQuery,
  useAdminConsoleQuery,
  useActivateNexus,
  useCheckNexusActivation,
  useListAIModels,
  useNexusActivationQuery,
  useOnePassKeySettingsQuery,
  useUpdateAISettings,
  useUpdateAdminConsole,
  useUpdateNexusActivationSettings,
  useUpdateOnePassKeySettings,
} from '@/lib/queries/admin'
import { useSearchParams } from '@/lib/router'
import type {
  AIProtocol,
  AISettings,
  AdminConsoleSettings,
  NexusActivationPayload,
  NexusActivationSettings,
  NexusActivationStatus,
  OnePassKeyHeaderSettings,
  OnePassKeyRoleMapping,
  OnePassKeySettings,
  PermissionKey,
  PermissionProfile,
  UserRole,
} from '@/types/api'
import { MATRIX_ROLE_OPTIONS, PERMISSION_GROUPS } from '../admin-metadata'

const AI_PROTOCOL_OPTIONS: Array<{ value: AIProtocol; label: string }> = [
  { value: 'response', label: 'Response' },
  { value: 'chat', label: 'Chat' },
  { value: 'anthropic', label: 'Anthropic' },
]

const AI_PROVIDER_EXAMPLES: Array<{ name: string; protocol: string; baseURL: string }> = [
  { name: 'OpenAI', protocol: 'Response / Chat', baseURL: 'https://api.openai.com/v1' },
  { name: 'Anthropic', protocol: 'Anthropic', baseURL: 'https://api.anthropic.com/v1' },
  { name: '阿里百炼', protocol: 'Chat', baseURL: 'https://dashscope.aliyuncs.com/compatible-mode/v1' },
  { name: '火山方舟', protocol: 'Chat', baseURL: 'https://ark.cn-beijing.volces.com/api/v3' },
  { name: 'DeepSeek', protocol: 'Chat', baseURL: 'https://api.deepseek.com/v1' },
]

type AdminConsoleSection = 'ai' | 'security' | 'roles' | 'license'

function normalizeAdminConsoleSection(value: string | null): AdminConsoleSection {
  switch (value) {
    case 'ai':
    case 'security':
    case 'license':
    case 'roles':
      return value
    default:
      return 'roles'
  }
}

export function AdminConsolePage() {
  const [searchParams] = useSearchParams()
  const section = normalizeAdminConsoleSection(searchParams.get('section'))

  switch (section) {
    case 'ai':
      return <AISettingsSection />
    case 'security':
      return <SecuritySection />
    case 'license':
      return <LicenseSection />
    case 'roles':
    default:
      return <RolesPermissionsSection />
  }
}

function AISettingsSection() {
  const aiSettingsQuery = useAISettingsQuery()
  const updateAISettings = useUpdateAISettings()
  const listAIModels = useListAIModels()
  const [aiDraft, setAIDraft] = useState<AISettings>(() => createDefaultAISettings())
  const [modelOptions, setModelOptions] = useState<string[]>([])

  useEffect(() => {
    if (aiSettingsQuery.isSuccess) {
      const next = cloneAISettings(aiSettingsQuery.data)
      setAIDraft(next)
      setModelOptions(next.model ? [next.model] : [])
    }
  }, [aiSettingsQuery.data, aiSettingsQuery.isSuccess])

  const handleAISettingsChange = <K extends keyof AISettings>(key: K, value: AISettings[K]) => {
    const shouldResetModel = key === 'protocol' || key === 'base_url' || key === 'api_key'
    if (shouldResetModel) {
      setModelOptions([])
    }
    setAIDraft((current) =>
      ({
        ...current,
        [key]: value,
        ...(shouldResetModel ? { model: '' } : {}),
      }),
    )
  }

  const handleFetchAIModels = async () => {
    try {
      const normalizedDraft = normalizeAISettingsDraft(aiDraft)
      if (normalizedDraft.base_url !== aiDraft.base_url) {
        setAIDraft(normalizedDraft)
      }
      const result = await listAIModels.mutateAsync({
        protocol: normalizedDraft.protocol,
        base_url: normalizedDraft.base_url,
        api_key: normalizedDraft.api_key,
        model: normalizedDraft.model,
      })
      const nextModels = uniqueStrings([
        ...result.models.map((model) => model.id),
        normalizedDraft.model,
      ])
      setModelOptions(nextModels)
      toast.success(nextModels.length > 0 ? '模型列表已更新' : '没有返回可选模型')
    } catch (err) {
      toast.error(getErrorMessage(err, '模型列表获取失败'))
    }
  }

  const handleSaveAISettings = async () => {
    try {
      const normalizedDraft = normalizeAISettingsDraft(aiDraft)
      const saved = await updateAISettings.mutateAsync(normalizedDraft)
      setAIDraft(cloneAISettings(saved))
      setModelOptions(uniqueStrings([saved.model, ...modelOptions]))
      toast.success('AI 配置已保存')
    } catch (err) {
      toast.error(getErrorMessage(err, 'AI 配置保存失败'))
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="AI 配置"
        description="配置数据问答使用的协议、BaseURL、API Key 和模型，变更后会影响 AI 查询入口。"
      />

      <AISettingsPanel
        draft={aiDraft}
        modelOptions={modelOptions}
        isLoading={aiSettingsQuery.isLoading}
        error={aiSettingsQuery.error}
        isFetchingModels={listAIModels.isPending}
        isSaving={updateAISettings.isPending}
        onChange={handleAISettingsChange}
        onFetchModels={handleFetchAIModels}
        onSave={handleSaveAISettings}
        onRefresh={() => aiSettingsQuery.refetch()}
      />
    </div>
  )
}

function SecuritySection() {
  const consoleQuery = useAdminConsoleQuery()
  const updateConsole = useUpdateAdminConsole()
  const onePassKeySettingsQuery = useOnePassKeySettingsQuery()
  const updateOnePassKeySettings = useUpdateOnePassKeySettings()
  const [draft, setDraft] = useState<AdminConsoleSettings | null>(null)
  const [onePassKeyDraft, setOnePassKeyDraft] = useState<OnePassKeySettings | null>(null)

  useEffect(() => {
    if (consoleQuery.data) {
      setDraft(cloneSettings(consoleQuery.data))
    }
  }, [consoleQuery.data])

  useEffect(() => {
    if (onePassKeySettingsQuery.data) {
      setOnePassKeyDraft(cloneOnePassKeySettings(onePassKeySettingsQuery.data))
    }
  }, [onePassKeySettingsQuery.data])

  const handleAlertChange = (key: keyof AdminConsoleSettings['alerts'], value: boolean | number) => {
    setDraft((current) => {
      if (!current) return current
      return {
        ...current,
        alerts: {
          ...current.alerts,
          [key]: value,
        },
      }
    })
  }

  const handleOnePassKeyRootChange = <K extends keyof OnePassKeySettings>(
    key: K,
    value: OnePassKeySettings[K],
  ) => {
    setOnePassKeyDraft((current) => (current ? { ...current, [key]: value } : current))
  }

  const handleOnePassKeyHeaderChange = <K extends keyof OnePassKeyHeaderSettings>(
    key: K,
    value: OnePassKeyHeaderSettings[K],
  ) => {
    setOnePassKeyDraft((current) =>
      current
        ? {
            ...current,
            headers: {
              ...current.headers,
              [key]: value,
            },
          }
        : current,
    )
  }

  const handleOnePassKeyRoleChange = <K extends keyof OnePassKeyRoleMapping>(
    key: K,
    value: OnePassKeyRoleMapping[K],
  ) => {
    setOnePassKeyDraft((current) =>
      current
        ? {
            ...current,
            role_mapping: {
              ...current.role_mapping,
              [key]: value,
            },
          }
        : current,
    )
  }

  const handleSaveOnePassKeySettings = async () => {
    if (!onePassKeyDraft) return
    try {
      const saved = await updateOnePassKeySettings.mutateAsync(onePassKeyDraft)
      setOnePassKeyDraft(cloneOnePassKeySettings(saved))
      toast.success('OnePassKey 配置已保存')
    } catch (err) {
      toast.error(getErrorMessage(err, 'OnePassKey 配置保存失败'))
    }
  }

  const handleSaveAlerts = async () => {
    if (!draft) return
    try {
      const saved = await updateConsole.mutateAsync(draft)
      setDraft(cloneSettings(saved))
      toast.success('安全提醒已保存')
    } catch (err) {
      toast.error(err instanceof Error ? err.message : '安全提醒保存失败')
    }
  }

  const handleRefresh = () => {
    void consoleQuery.refetch()
    void onePassKeySettingsQuery.refetch()
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="安全"
        description="维护 OnePassKey 登录映射、身份 Header 和控制台风险提醒策略。"
        actions={
          <>
            <Button
              variant="outline"
              onClick={handleRefresh}
              disabled={consoleQuery.isFetching || onePassKeySettingsQuery.isFetching}
            >
              <RefreshCwIcon className="size-4" aria-hidden="true" />
              刷新
            </Button>
            <Button onClick={handleSaveAlerts} disabled={!draft || updateConsole.isPending}>
              <SaveIcon className="size-4" aria-hidden="true" />
              保存提醒
            </Button>
          </>
        }
      />

      <OnePassKeySettingsPanel
        draft={onePassKeyDraft}
        isLoading={onePassKeySettingsQuery.isLoading}
        error={onePassKeySettingsQuery.error}
        isSaving={updateOnePassKeySettings.isPending}
        onRootChange={handleOnePassKeyRootChange}
        onHeaderChange={handleOnePassKeyHeaderChange}
        onRoleChange={handleOnePassKeyRoleChange}
        onSave={handleSaveOnePassKeySettings}
        onRefresh={() => onePassKeySettingsQuery.refetch()}
      />

      <AlertPolicyPanel
        draft={draft}
        isLoading={consoleQuery.isLoading}
        error={consoleQuery.error}
        onChange={handleAlertChange}
        onRefresh={() => consoleQuery.refetch()}
      />
    </div>
  )
}

function RolesPermissionsSection() {
  const consoleQuery = useAdminConsoleQuery()
  const updateConsole = useUpdateAdminConsole()
  const [draft, setDraft] = useState<AdminConsoleSettings | null>(null)

  useEffect(() => {
    if (consoleQuery.data) {
      setDraft(cloneSettings(consoleQuery.data))
    }
  }, [consoleQuery.data])

  const permissionTotal = useMemo(
    () => PERMISSION_GROUPS.reduce((sum, group) => sum + group.permissions.length, 0),
    [],
  )

  const enabledByRole = useMemo(() => {
    if (!draft) return []
    return MATRIX_ROLE_OPTIONS.map((role) => ({
      role: role.value,
      label: role.label,
      count: countEnabled(draft.permissions[role.value] ?? {}),
    }))
  }, [draft])

  const handlePermissionChange = (role: UserRole, permission: PermissionKey, checked: boolean) => {
    setDraft((current) => {
      if (!current) return current
      return {
        ...current,
        permissions: {
          ...current.permissions,
          [role]: {
            ...(current.permissions[role] ?? {}),
            [permission]: checked,
          },
        },
      }
    })
  }

  const handleSave = async () => {
    if (!draft) return
    try {
      const saved = await updateConsole.mutateAsync(draft)
      setDraft(cloneSettings(saved))
      toast.success('控制台配置已保存')
    } catch (err) {
      toast.error(err instanceof Error ? err.message : '控制台配置保存失败')
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="角色与权限"
        description="维护各角色的业务能力矩阵，保存后会立即影响后台授权判断。"
        actions={
          <>
            <Button variant="outline" onClick={() => consoleQuery.refetch()} disabled={consoleQuery.isFetching}>
              <RefreshCwIcon className="size-4" aria-hidden="true" />
              刷新
            </Button>
            <Button onClick={handleSave} disabled={!draft || updateConsole.isPending}>
              <SaveIcon className="size-4" aria-hidden="true" />
              保存控制台
            </Button>
          </>
        }
      />

      {consoleQuery.isLoading ? (
        <div className="space-y-4">
          <Skeleton className="h-24 rounded-xl" />
          <Skeleton className="h-96 rounded-xl" />
        </div>
      ) : consoleQuery.error ? (
        <ErrorState error={consoleQuery.error} onRetry={() => consoleQuery.refetch()} />
      ) : !draft ? (
        <EmptyState
          title="没有控制台配置"
          description="后端没有返回角色权限矩阵。"
          icon={<Settings2Icon className="size-6" aria-hidden="true" />}
        />
      ) : (
        <>
          <div className="grid gap-3 md:grid-cols-3">
            <SummaryCard
              label="角色数量"
              value={`${MATRIX_ROLE_OPTIONS.length} 个角色`}
              helper="覆盖老板、管理员和门店协作角色"
            />
            <SummaryCard
              label="权限点"
              value={`${permissionTotal} 项`}
              helper="按业务链路与治理能力分组"
            />
            <SummaryCard
              label="最近更新"
              value={formatDate(draft.updated_at)}
              helper={operatorHelper(draft)}
            />
          </div>

          <section className="space-y-4">
            <div className="grid gap-3 md:grid-cols-3 xl:grid-cols-5">
              {enabledByRole.map((item) => (
                <div key={item.role} className="rounded-xl border bg-card px-4 py-3">
                  <p className="text-xs font-medium text-muted-foreground">{item.label}</p>
                  <p className="mt-1 text-xl font-semibold">
                    {item.count}/{permissionTotal}
                  </p>
                </div>
              ))}
            </div>

            <Tabs defaultValue={PERMISSION_GROUPS[0]?.value ?? 'document-governance'} className="gap-4">
              <div className="overflow-x-auto rounded-xl border bg-card px-3 py-2">
                <TabsList variant="line" className="h-auto w-max justify-start gap-2">
                  {PERMISSION_GROUPS.map((group) => (
                    <TabsTrigger
                      key={group.value}
                      value={group.value}
                      className="h-10 flex-none rounded-lg px-3"
                    >
                      {group.title}
                      <span className="rounded-full bg-muted px-2 py-0.5 text-[11px] text-muted-foreground">
                        {group.permissions.length}
                      </span>
                    </TabsTrigger>
                  ))}
                </TabsList>
              </div>

              {PERMISSION_GROUPS.map((group) => (
                <TabsContent key={group.value} value={group.value}>
                  <div className="rounded-xl border bg-card">
                    <div className="border-b px-4 py-3">
                      <h2 className="text-sm font-semibold">{group.title}</h2>
                      <p className="mt-1 text-xs text-muted-foreground">{group.description}</p>
                    </div>
                    <div className="overflow-x-auto">
                      <table className="w-full min-w-[980px] text-sm">
                        <thead className="bg-muted/40">
                          <tr>
                            <th className="w-[220px] px-4 py-3 text-left font-medium">权限</th>
                            {MATRIX_ROLE_OPTIONS.map((role) => (
                              <th key={role.value} className="px-3 py-3 text-center font-medium">
                                {role.label}
                              </th>
                            ))}
                          </tr>
                        </thead>
                        <tbody>
                          {group.permissions.map((permission) => (
                            <tr key={permission.key} className="border-t">
                              <td className="px-4 py-2.5 text-muted-foreground">{permission.label}</td>
                              {MATRIX_ROLE_OPTIONS.map((role) => {
                                const checked = !!draft.permissions[role.value]?.[permission.key]
                                const locked = role.value === 'owner'
                                return (
                                  <td key={`${role.value}-${permission.key}`} className="px-3 py-2.5 text-center">
                                    <input
                                      type="checkbox"
                                      aria-label={`${role.value}-${permission.key}`}
                                      checked={checked}
                                      disabled={locked}
                                      onChange={(event) =>
                                        handlePermissionChange(role.value, permission.key, event.target.checked)
                                      }
                                      className="size-4 rounded border-border accent-[var(--primary)] disabled:opacity-60"
                                    />
                                  </td>
                                )
                              })}
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  </div>
                </TabsContent>
              ))}
            </Tabs>
          </section>
        </>
      )}
    </div>
  )
}

function LicenseSection() {
  const activationQuery = useNexusActivationQuery()
  const activateNexus = useActivateNexus()
  const updateActivationSettings = useUpdateNexusActivationSettings()
  const checkNexusActivation = useCheckNexusActivation()
  const [settingsDraft, setSettingsDraft] = useState<NexusActivationSettings>(() => createDefaultNexusActivationSettings())
  const [activationDraft, setActivationDraft] = useState<NexusActivationPayload>({
    code: '',
    organization: '',
    email: '',
  })

  useEffect(() => {
    if (activationQuery.data) {
      setSettingsDraft(cloneNexusActivationSettings(activationQuery.data))
    }
  }, [activationQuery.data])

  const handleSettingsChange = <K extends keyof NexusActivationSettings>(
    key: K,
    value: NexusActivationSettings[K],
  ) => {
    setSettingsDraft((current) => ({ ...current, [key]: value }))
  }

  const handleSaveNexusSettings = async () => {
    try {
      const status = await updateActivationSettings.mutateAsync(settingsDraft)
      setSettingsDraft(cloneNexusActivationSettings(status))
      if (status.error_code) {
        toast.warning(status.error_message || 'Nexus 配置已保存，等待复检')
      } else {
        toast.success('Nexus 配置已保存')
      }
    } catch (err) {
      toast.error(getErrorMessage(err, 'Nexus 配置保存失败'))
    }
  }

  const handleActivationChange = <K extends keyof NexusActivationPayload>(
    key: K,
    value: NexusActivationPayload[K],
  ) => {
    setActivationDraft((current) => ({ ...current, [key]: value }))
  }

  const handleActivateNexus = async () => {
    try {
      const email = activationDraft.email?.trim()
      const status = await activateNexus.mutateAsync({
        code: activationDraft.code.trim(),
        organization: activationDraft.organization.trim(),
        ...(email ? { email } : {}),
      })
      setActivationDraft({
        code: '',
        organization: activationDraft.organization,
        email: activationDraft.email ?? '',
      })
      if (status.error_code) {
        toast.warning(status.error_message || '激活已保存，等待校验配置补齐')
      } else {
        toast.success('Nexus 激活成功')
      }
    } catch (err) {
      toast.error(getErrorMessage(err, 'Nexus 激活失败'))
    }
  }

  const handleCheckNexusActivation = async () => {
    try {
      const status = await checkNexusActivation.mutateAsync()
      if (status.error_code) {
        toast.warning(status.error_message || 'Nexus 校验未通过')
      } else {
        toast.success('Nexus 校验通过')
      }
    } catch (err) {
      toast.error(getErrorMessage(err, 'Nexus 校验失败'))
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="许可证"
        description="配置 Nexus 服务、兑换项目激活码，并查看当前许可证状态。"
      />

      <NexusSettingsPanel
        draft={settingsDraft}
        isLoading={activationQuery.isLoading}
        error={activationQuery.error}
        isSaving={updateActivationSettings.isPending}
        onChange={handleSettingsChange}
        onSave={handleSaveNexusSettings}
        onRefresh={() => activationQuery.refetch()}
      />

      <NexusActivationPanel
        status={activationQuery.data ?? null}
        draft={activationDraft}
        isLoading={activationQuery.isLoading}
        error={activationQuery.error}
        isActivating={activateNexus.isPending}
        isChecking={checkNexusActivation.isPending}
        onChange={handleActivationChange}
        onActivate={handleActivateNexus}
        onCheck={handleCheckNexusActivation}
        onRefresh={() => activationQuery.refetch()}
      />
    </div>
  )
}

function AlertPolicyPanel({
  draft,
  isLoading,
  error,
  onChange,
  onRefresh,
}: {
  draft: AdminConsoleSettings | null
  isLoading: boolean
  error: unknown
  onChange: (key: keyof AdminConsoleSettings['alerts'], value: boolean | number) => void
  onRefresh: () => void
}) {
  if (isLoading) {
    return (
      <section className="rounded-xl border bg-card p-4">
        <Skeleton className="h-24 rounded-lg" />
      </section>
    )
  }

  if (error) {
    return (
      <section className="rounded-xl border bg-card p-4">
        <ErrorState error={error} onRetry={onRefresh} className="py-8" />
      </section>
    )
  }

  if (!draft) {
    return (
      <section className="rounded-xl border bg-card p-4">
        <EmptyState
          title="没有提醒策略"
          description="后端没有返回控制台提醒配置。"
          icon={<Settings2Icon className="size-6" aria-hidden="true" />}
        />
      </section>
    )
  }

  return (
    <section className="rounded-xl border bg-card p-4">
      <div className="mb-4 space-y-1">
        <h2 className="text-sm font-semibold">提醒策略</h2>
        <p className="text-xs text-muted-foreground">
          控制工作台、通知和结算提醒是否展示重点风险。
        </p>
      </div>
      <div className="grid gap-4 md:grid-cols-4">
        <CheckboxField
          label="低库存提醒"
          ariaLabel="low_stock_enabled"
          checked={draft.alerts.low_stock_enabled}
          onChange={(checked) => onChange('low_stock_enabled', checked)}
        />
        <CheckboxField
          label="待审核提醒"
          ariaLabel="pending_review_enabled"
          checked={draft.alerts.pending_review_enabled}
          onChange={(checked) => onChange('pending_review_enabled', checked)}
        />
        <CheckboxField
          label="结算逾期提醒"
          ariaLabel="settlement_overdue_enabled"
          checked={draft.alerts.settlement_overdue_enabled}
          onChange={(checked) => onChange('settlement_overdue_enabled', checked)}
        />
        <div className="space-y-1.5">
          <Label htmlFor="settlement-overdue-grace-days">超期宽限天数</Label>
          <Input
            id="settlement-overdue-grace-days"
            aria-label="settlement_overdue_grace_days"
            type="number"
            min={0}
            max={60}
            value={draft.alerts.settlement_overdue_grace_days}
            onChange={(event) => onChange('settlement_overdue_grace_days', Number(event.target.value))}
          />
        </div>
      </div>
    </section>
  )
}

function SummaryCard({ label, value, helper }: { label: string; value: string; helper: string }) {
  return (
    <div className="rounded-xl border bg-card px-4 py-3">
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <p className="mt-1 text-xl font-semibold">{value}</p>
      <p className="mt-1 text-xs text-muted-foreground">{helper}</p>
    </div>
  )
}

function NexusSettingsPanel({
  draft,
  isLoading,
  error,
  isSaving,
  onChange,
  onSave,
  onRefresh,
}: {
  draft: NexusActivationSettings
  isLoading: boolean
  error: unknown
  isSaving: boolean
  onChange: <K extends keyof NexusActivationSettings>(key: K, value: NexusActivationSettings[K]) => void
  onSave: () => void
  onRefresh: () => void
}) {
  const pinnedValue = draft.pinned_spki_hashes.join('\n')
  const canSave =
    !isSaving &&
    (!draft.enabled ||
      (draft.server_url.trim().length > 0 &&
        draft.project_slug.trim().length > 0 &&
        draft.component_slug.trim().length > 0))

  return (
    <section className="rounded-xl border bg-card p-4">
      <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1">
          <h2 className="flex items-center gap-2 text-sm font-semibold">
            <Settings2Icon className="size-4 text-muted-foreground" aria-hidden="true" />
            Nexus 服务配置
          </h2>
          <p className="text-xs text-muted-foreground">配置许可证服务地址、项目标识和校验公钥。</p>
        </div>
        <Button variant="outline" size="sm" onClick={onRefresh} disabled={isLoading}>
          <RefreshCwIcon className="size-4" aria-hidden="true" />
          刷新
        </Button>
      </div>

      {isLoading ? (
        <div className="space-y-4">
          <div className="grid gap-4 md:grid-cols-3">
            <Skeleton className="h-16 rounded-lg" />
            <Skeleton className="h-16 rounded-lg" />
            <Skeleton className="h-16 rounded-lg" />
          </div>
          <Skeleton className="h-28 rounded-lg" />
        </div>
      ) : error ? (
        <ErrorState error={error} onRetry={onRefresh} className="py-8" />
      ) : (
        <div className="space-y-5">
          <CheckboxField
            label="启用 Nexus 激活"
            ariaLabel="nexus_enabled"
            checked={draft.enabled}
            onChange={(checked) => onChange('enabled', checked)}
          />

          <div className="grid gap-4 md:grid-cols-3">
            <div className="space-y-1.5">
              <Label htmlFor="nexus-server-url">服务地址</Label>
              <Input
                id="nexus-server-url"
                value={draft.server_url}
                onChange={(event) => onChange('server_url', event.target.value)}
                placeholder="https://guard.example.com"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="nexus-project-slug">项目标识</Label>
              <Input
                id="nexus-project-slug"
                value={draft.project_slug}
                onChange={(event) => onChange('project_slug', event.target.value)}
                placeholder="cloudpsi"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="nexus-component-slug">组件标识</Label>
              <Input
                id="nexus-component-slug"
                value={draft.component_slug}
                onChange={(event) => onChange('component_slug', event.target.value)}
                placeholder="backend"
              />
            </div>
          </div>

          <div className="grid gap-4 lg:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="nexus-public-key">公钥 PEM</Label>
              <Textarea
                id="nexus-public-key"
                value={draft.public_key_pem}
                onChange={(event) => onChange('public_key_pem', event.target.value)}
                placeholder="-----BEGIN PUBLIC KEY-----"
                className="min-h-28 font-mono text-xs"
              />
            </div>
            <div className="space-y-4">
              <CheckboxField
                label="允许系统 CA 信任"
                ariaLabel="nexus_allow_system_trust"
                checked={draft.allow_system_trust}
                onChange={(checked) => onChange('allow_system_trust', checked)}
              />
              <div className="space-y-1.5">
                <Label htmlFor="nexus-spki-pins">SPKI Pins</Label>
                <Textarea
                  id="nexus-spki-pins"
                  value={pinnedValue}
                  onChange={(event) => onChange('pinned_spki_hashes', splitLines(event.target.value))}
                  placeholder="sha256/..."
                  className="min-h-20 font-mono text-xs"
                />
              </div>
            </div>
          </div>

          <div className="flex justify-end">
            <Button onClick={onSave} disabled={!canSave}>
              <SaveIcon className="size-4" aria-hidden="true" />
              保存配置
            </Button>
          </div>
        </div>
      )}
    </section>
  )
}

function NexusActivationPanel({
  status,
  draft,
  isLoading,
  error,
  isActivating,
  isChecking,
  onChange,
  onActivate,
  onCheck,
  onRefresh,
}: {
  status: NexusActivationStatus | null
  draft: NexusActivationPayload
  isLoading: boolean
  error: unknown
  isActivating: boolean
  isChecking: boolean
  onChange: <K extends keyof NexusActivationPayload>(key: K, value: NexusActivationPayload[K]) => void
  onActivate: () => void
  onCheck: () => void
  onRefresh: () => void
}) {
  const canActivate =
    !!status?.enabled && draft.code.trim().length > 0 && draft.organization.trim().length > 0 && !isActivating
  const canCheck = !!status?.activated && !isChecking

  return (
    <section className="rounded-xl border bg-card p-4">
      <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1">
          <h2 className="flex items-center gap-2 text-sm font-semibold">
            <KeyRoundIcon className="size-4 text-muted-foreground" aria-hidden="true" />
            Nexus 项目激活
          </h2>
          <p className="text-xs text-muted-foreground">兑换项目激活码，并同步当前许可证状态。</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" onClick={onRefresh} disabled={isLoading}>
            <RefreshCwIcon className="size-4" aria-hidden="true" />
            刷新
          </Button>
          <Button variant="outline" size="sm" onClick={onCheck} disabled={!canCheck}>
            <ShieldCheckIcon className="size-4" aria-hidden="true" />
            复检
          </Button>
        </div>
      </div>

      {isLoading ? (
        <div className="space-y-4">
          <div className="grid gap-3 md:grid-cols-4">
            <Skeleton className="h-20 rounded-lg" />
            <Skeleton className="h-20 rounded-lg" />
            <Skeleton className="h-20 rounded-lg" />
            <Skeleton className="h-20 rounded-lg" />
          </div>
          <Skeleton className="h-20 rounded-lg" />
        </div>
      ) : error ? (
        <ErrorState error={error} onRetry={onRefresh} className="py-8" />
      ) : status ? (
        <div className="space-y-4">
          <div className="grid gap-3 md:grid-cols-4">
            <SummaryCard
              label="激活状态"
              value={activationStateLabel(status)}
              helper={status.activated ? `许可证 *${status.license_key_suffix || '-'}` : '等待激活码'}
            />
            <SummaryCard
              label="校验状态"
              value={status.verifiable ? '可校验' : '待配置'}
              helper={status.configured ? `${status.project_slug}/${status.component_slug}` : '缺少项目配置'}
            />
            <SummaryCard
              label="到期时间"
              value={formatDate(status.expires_at)}
              helper="Nexus 返回的许可证有效期"
            />
            <SummaryCard
              label="最近复检"
              value={formatDate(status.last_checked_at)}
              helper={operatorHelper(status, '尚无记录')}
            />
          </div>

          {status.error_code ? (
            <div className="rounded-lg border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">
              <span className="font-medium">{status.error_code}</span>
              {status.error_message ? <span className="ml-2">{status.error_message}</span> : null}
            </div>
          ) : (
            <div className="flex flex-wrap items-center gap-2 rounded-lg border bg-background px-3 py-2">
              <Badge variant={status.enabled ? 'default' : 'outline'}>
                {status.enabled ? 'Nexus 已启用' : 'Nexus 未启用'}
              </Badge>
              <Badge variant={status.activated ? 'default' : 'outline'}>
                {activationStateLabel(status)}
              </Badge>
            </div>
          )}

          <div className="grid gap-4 md:grid-cols-[minmax(220px,1fr)_minmax(180px,0.8fr)_minmax(180px,0.8fr)_auto] md:items-end">
            <div className="space-y-1.5">
              <Label htmlFor="nexus-code">激活码</Label>
              <Input
                id="nexus-code"
                value={draft.code}
                onChange={(event) => onChange('code', event.target.value)}
                placeholder="CDK-..."
                autoComplete="off"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="nexus-organization">组织名称</Label>
              <Input
                id="nexus-organization"
                value={draft.organization}
                onChange={(event) => onChange('organization', event.target.value)}
                placeholder="公司或团队"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="nexus-email">邮箱</Label>
              <Input
                id="nexus-email"
                value={draft.email ?? ''}
                onChange={(event) => onChange('email', event.target.value)}
                placeholder="admin@example.com"
                type="email"
              />
            </div>
            <Button onClick={onActivate} disabled={!canActivate}>
              <KeyRoundIcon className="size-4" aria-hidden="true" />
              激活
            </Button>
          </div>
        </div>
      ) : (
        <EmptyState
          title="没有 Nexus 状态"
          description="后端没有返回 Nexus 激活状态。"
          icon={<KeyRoundIcon className="size-6" aria-hidden="true" />}
        />
      )}
    </section>
  )
}

function AISettingsPanel({
  draft,
  modelOptions,
  isLoading,
  error,
  isFetchingModels,
  isSaving,
  onChange,
  onFetchModels,
  onSave,
  onRefresh,
}: {
  draft: AISettings
  modelOptions: string[]
  isLoading: boolean
  error: unknown
  isFetchingModels: boolean
  isSaving: boolean
  onChange: <K extends keyof AISettings>(key: K, value: AISettings[K]) => void
  onFetchModels: () => void
  onSave: () => void
  onRefresh: () => void
}) {
  const normalizedBaseURL = normalizeAIBaseURL(draft.protocol, draft.base_url)
  const modelListURL = normalizedBaseURL ? `${normalizedBaseURL}/models` : ''

  return (
    <section className="rounded-xl border bg-card p-4">
      <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1">
          <h2 className="flex items-center gap-2 text-sm font-semibold">
            <BotIcon className="size-4 text-muted-foreground" aria-hidden="true" />
            AI 配置
          </h2>
          <p className="text-xs text-muted-foreground">配置数据问答使用的协议、BaseURL、API Key 和模型。</p>
        </div>
        <Button variant="outline" size="sm" onClick={onRefresh} disabled={isLoading}>
          <RefreshCwIcon className="size-4" aria-hidden="true" />
          刷新
        </Button>
      </div>

      {isLoading ? (
        <div className="flex flex-col gap-4">
          <div className="flex flex-col gap-4 lg:flex-row">
            <Skeleton className="h-16 rounded-lg lg:w-56" />
            <Skeleton className="h-16 flex-1 rounded-lg" />
          </div>
          <div className="flex flex-col gap-4 lg:flex-row">
            <Skeleton className="h-16 flex-1 rounded-lg" />
            <Skeleton className="h-16 flex-1 rounded-lg" />
          </div>
          <Skeleton className="h-28 rounded-lg" />
        </div>
      ) : error ? (
        <ErrorState error={error} onRetry={onRefresh} className="py-8" />
      ) : (
        <div className="flex flex-col gap-5">
          <div className="flex flex-col gap-4 lg:flex-row">
            <div className="space-y-1.5 lg:w-56">
              <Label>提供商协议</Label>
              <Select value={draft.protocol} onValueChange={(value) => onChange('protocol', value as AIProtocol)}>
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="选择协议" />
                </SelectTrigger>
                <SelectContent>
                  {AI_PROTOCOL_OPTIONS.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      {option.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="min-w-0 flex-1 space-y-1.5">
              <Label htmlFor="ai-base-url">BaseURL</Label>
              <Input
                id="ai-base-url"
                value={draft.base_url}
                onChange={(event) => onChange('base_url', event.target.value)}
                placeholder="https://api.openai.com"
              />
              <p className="text-xs text-muted-foreground">
                {modelListURL
                  ? `保存或获取模型前会规范为：${normalizedBaseURL}`
                  : '填写根地址即可；没有 /v1、/v3 等版本段时会自动补 /v1。'}
              </p>
            </div>
          </div>

          <div className="flex flex-col gap-4 lg:flex-row">
            <div className="min-w-0 flex-1 space-y-1.5">
              <Label htmlFor="ai-api-key">API Key</Label>
              <Input
                id="ai-api-key"
                type="password"
                value={draft.api_key}
                onChange={(event) => onChange('api_key', event.target.value)}
                placeholder="sk-..."
                autoComplete="off"
              />
            </div>

            <div className="min-w-0 flex-1 space-y-1.5">
              <Label>模型</Label>
              <Select
                value={draft.model}
                onValueChange={(value) => onChange('model', value)}
                disabled={modelOptions.length === 0}
              >
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="先获取模型" />
                </SelectTrigger>
                <SelectContent>
                  {modelOptions.map((model) => (
                    <SelectItem key={model} value={model}>
                      {model}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>

          <div className="rounded-lg border bg-background px-3 py-3">
            <p className="text-xs font-medium text-muted-foreground">常见厂商填写方式</p>
            <div className="mt-2 flex flex-wrap gap-2">
              {AI_PROVIDER_EXAMPLES.map((item) => (
                <span
                  key={item.name}
                  className="rounded-full border bg-card px-3 py-1 text-xs text-muted-foreground"
                >
                  <span className="font-medium text-foreground">{item.name}</span>
                  <span className="mx-1">·</span>
                  {item.protocol}
                  <span className="mx-1">·</span>
                  <span className="font-mono">{item.baseURL}</span>
                </span>
              ))}
            </div>
            <p className="mt-2 break-all text-xs text-muted-foreground">
              模型列表接口：{modelListURL || '等待填写 BaseURL'}
            </p>
          </div>

          <div className="flex flex-col gap-2 sm:flex-row sm:justify-end">
            <Button
              variant="outline"
              onClick={onFetchModels}
              disabled={isFetchingModels || !draft.base_url.trim() || !draft.api_key.trim()}
            >
              <WandSparklesIcon className="size-4" aria-hidden="true" />
              获取模型
            </Button>
            <Button
              onClick={onSave}
              disabled={isSaving || !draft.base_url.trim() || !draft.api_key.trim() || !draft.model.trim()}
            >
              <SaveIcon className="size-4" aria-hidden="true" />
              保存
            </Button>
          </div>
        </div>
      )}
    </section>
  )
}

function OnePassKeySettingsPanel({
  draft,
  isLoading,
  error,
  isSaving,
  onRootChange,
  onHeaderChange,
  onRoleChange,
  onSave,
  onRefresh,
}: {
  draft: OnePassKeySettings | null
  isLoading: boolean
  error: unknown
  isSaving: boolean
  onRootChange: <K extends keyof OnePassKeySettings>(key: K, value: OnePassKeySettings[K]) => void
  onHeaderChange: <K extends keyof OnePassKeyHeaderSettings>(key: K, value: OnePassKeyHeaderSettings[K]) => void
  onRoleChange: <K extends keyof OnePassKeyRoleMapping>(key: K, value: OnePassKeyRoleMapping[K]) => void
  onSave: () => void
  onRefresh: () => void
}) {
  return (
    <section className="rounded-xl border bg-card p-4">
      <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1">
          <h2 className="flex items-center gap-2 text-sm font-semibold">
            <FingerprintIcon className="size-4 text-muted-foreground" aria-hidden="true" />
            OnePassKey 登录配置
          </h2>
          <p className="text-xs text-muted-foreground">配置 Lazycat 身份 Header、默认角色和账号生成规则。</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" onClick={onRefresh} disabled={isLoading}>
            <RefreshCwIcon className="size-4" aria-hidden="true" />
            刷新
          </Button>
          <Button size="sm" onClick={onSave} disabled={!draft || isSaving}>
            <SaveIcon className="size-4" aria-hidden="true" />
            保存
          </Button>
        </div>
      </div>

      {isLoading ? (
        <div className="grid gap-4 md:grid-cols-3">
          <Skeleton className="h-16 rounded-lg" />
          <Skeleton className="h-16 rounded-lg" />
          <Skeleton className="h-16 rounded-lg" />
        </div>
      ) : error ? (
        <ErrorState error={error} onRetry={onRefresh} className="py-8" />
      ) : draft ? (
        <div className="space-y-5">
          <CheckboxField
            label="启用 OnePassKey 登录"
            checked={draft.enabled}
            onChange={(checked) => onRootChange('enabled', checked)}
          />

          <div className="grid gap-4 md:grid-cols-3">
            <div className="space-y-1.5">
              <Label htmlFor="onepasskey-user-id-header">用户 ID Header</Label>
              <Input
                id="onepasskey-user-id-header"
                value={draft.headers.user_id}
                onChange={(event) => onHeaderChange('user_id', event.target.value)}
                placeholder="X-HC-User-ID"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="onepasskey-user-role-header">用户角色 Header</Label>
              <Input
                id="onepasskey-user-role-header"
                value={draft.headers.user_role}
                onChange={(event) => onHeaderChange('user_role', event.target.value)}
                placeholder="X-HC-User-Role"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="onepasskey-device-id-header">设备 Header</Label>
              <Input
                id="onepasskey-device-id-header"
                value={draft.headers.device_id}
                onChange={(event) => onHeaderChange('device_id', event.target.value)}
                placeholder="X-HC-Device-ID"
              />
            </div>
          </div>

          <div className="grid gap-4 md:grid-cols-3">
            <RoleSelect
              label="ADMIN 映射"
              value={draft.role_mapping.admin}
              onChange={(value) => onRoleChange('admin', value)}
            />
            <RoleSelect
              label="NORMAL 映射"
              value={draft.role_mapping.normal}
              onChange={(value) => onRoleChange('normal', value)}
            />
            <RoleSelect
              label="首个用户角色"
              value={draft.role_mapping.first_user}
              onChange={(value) => onRoleChange('first_user', value)}
            />
          </div>

          <div className="grid gap-4 md:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="onepasskey-subject-prefix">Subject 前缀</Label>
              <Input
                id="onepasskey-subject-prefix"
                value={draft.subject_prefix}
                onChange={(event) => onRootChange('subject_prefix', event.target.value)}
                placeholder="onepasskey:"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="onepasskey-email-domain">邮箱域</Label>
              <Input
                id="onepasskey-email-domain"
                value={draft.email_domain}
                onChange={(event) => onRootChange('email_domain', event.target.value)}
                placeholder="onepasskey.local"
              />
            </div>
          </div>
        </div>
      ) : (
        <EmptyState
          title="没有 OnePassKey 配置"
          description="后端没有返回 OnePassKey 配置。"
          icon={<FingerprintIcon className="size-6" aria-hidden="true" />}
        />
      )}
    </section>
  )
}

function RoleSelect({
  label,
  value,
  onChange,
}: {
  label: string
  value: string
  onChange: (value: UserRole) => void
}) {
  return (
    <div className="space-y-1.5">
      <Label>{label}</Label>
      <Select value={value} onValueChange={(nextValue) => onChange(nextValue as UserRole)}>
        <SelectTrigger className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {MATRIX_ROLE_OPTIONS.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}

function CheckboxField({
  label,
  ariaLabel,
  checked,
  onChange,
}: {
  label: string
  ariaLabel?: string
  checked: boolean
  onChange: (checked: boolean) => void
}) {
  return (
    <label className="flex min-h-10 items-center gap-2 rounded-md border bg-background px-3 py-2 text-sm">
      <input
        type="checkbox"
        aria-label={ariaLabel}
        checked={checked}
        onChange={(event) => onChange(event.target.checked)}
        className="size-4 rounded border-border accent-[var(--primary)]"
      />
      {label}
    </label>
  )
}

function countEnabled(profile: PermissionProfile): number {
  return PERMISSION_GROUPS.flatMap((group) => group.permissions).filter(
    (permission) => !!profile[permission.key],
  ).length
}

function operatorHelper(
  item: { updated_by?: string; updated_by_name?: string } | null | undefined,
  emptyText = '尚无操作者记录',
): string {
  const operator = item?.updated_by_name || item?.updated_by || ''
  return operator ? `操作者 ${operator}` : emptyText
}

function cloneSettings(settings: AdminConsoleSettings): AdminConsoleSettings {
  return JSON.parse(JSON.stringify(settings)) as AdminConsoleSettings
}

function cloneAISettings(settings: Partial<AISettings> | null | undefined): AISettings {
  const cloned = JSON.parse(JSON.stringify(settings ?? {})) as Partial<AISettings>
  return {
    ...createDefaultAISettings(),
    ...cloned,
    protocol: cloned.protocol ?? 'chat',
    base_url: cloned.base_url ?? '',
    api_key: cloned.api_key ?? '',
    model: cloned.model ?? '',
    updated_by: cloned.updated_by ?? '',
    updated_at: cloned.updated_at ?? '',
  }
}

function createDefaultAISettings(): AISettings {
  return {
    protocol: 'chat',
    base_url: '',
    api_key: '',
    model: '',
    updated_by: '',
    updated_at: '',
  }
}

function normalizeAISettingsDraft(settings: AISettings): AISettings {
  return {
    ...settings,
    base_url: normalizeAIBaseURL(settings.protocol, settings.base_url),
    api_key: settings.api_key.trim(),
    model: settings.model.trim(),
  }
}

function normalizeAIBaseURL(protocol: AIProtocol, value: string): string {
  const trimmed = value.trim().replace(/\/+$/, '')
  if (!trimmed || !shouldAppendAIVersion(protocol)) return trimmed

  try {
    const parsed = new URL(trimmed)
    if (hasAPIVersionSegment(parsed.pathname)) {
      return trimmed
    }
    parsed.pathname = `${parsed.pathname.replace(/\/+$/, '')}/v1`
    return parsed.toString().replace(/\/+$/, '')
  } catch {
    return trimmed
  }
}

function shouldAppendAIVersion(protocol: AIProtocol): boolean {
  switch (protocol) {
    case 'response':
    case 'chat':
    case 'anthropic':
      return true
    default:
      return true
  }
}

function hasAPIVersionSegment(pathname: string): boolean {
  return pathname
    .split('/')
    .filter(Boolean)
    .some((segment) => /^v\d+[a-z0-9.-]*$/i.test(segment))
}

function createDefaultNexusActivationSettings(): NexusActivationSettings {
  return {
    enabled: false,
    server_url: '',
    public_key_pem: '',
    project_slug: '',
    component_slug: '',
    allow_system_trust: true,
    pinned_spki_hashes: [],
  }
}

function cloneNexusActivationSettings(
  status: Partial<NexusActivationStatus> | null | undefined,
): NexusActivationSettings {
  const cloned = JSON.parse(JSON.stringify(status ?? {})) as Partial<NexusActivationStatus>
  return {
    ...createDefaultNexusActivationSettings(),
    enabled: cloned.enabled ?? false,
    server_url: cloned.server_url ?? '',
    public_key_pem: cloned.public_key_pem ?? '',
    project_slug: cloned.project_slug ?? '',
    component_slug: cloned.component_slug ?? '',
    allow_system_trust: cloned.allow_system_trust ?? true,
    pinned_spki_hashes: Array.isArray(cloned.pinned_spki_hashes)
      ? uniqueStrings(cloned.pinned_spki_hashes)
      : [],
  }
}

function cloneOnePassKeySettings(settings: OnePassKeySettings): OnePassKeySettings {
  return JSON.parse(JSON.stringify(settings)) as OnePassKeySettings
}

function uniqueStrings(values: string[]): string[] {
  return Array.from(new Set(values.map((value) => value.trim()).filter(Boolean)))
}

function splitLines(value: string): string[] {
  return uniqueStrings(value.split(/\r?\n|,/))
}

function activationStateLabel(status: NexusActivationStatus): string {
  if (!status.enabled) return '未启用'
  if (!status.activated) return '未激活'
  if (status.error_code) return '需处理'
  switch (status.state) {
    case 'ACTIVE':
      return '已激活'
    case 'GRACE':
      return '宽限中'
    case 'LOCKED':
      return '已锁定'
    case 'BANNED':
      return '已封禁'
    case 'ERROR':
      return '异常'
    default:
      return status.state || '已激活'
  }
}

function formatDate(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return date.toLocaleString('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}
