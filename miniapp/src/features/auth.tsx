import React, { useEffect, useState } from 'react'
import Taro, { useLoad } from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import { AppShell, GhostButton, IconGlyph, PrimaryButton, TextField } from '@/components'
import { getAuthOptions, loadCurrentUser, loginWithPassword, loginWithWechat } from '@/services/auth'
import * as storage from '@/utils/storage'
import { availableRoles, roleLabel, setActiveRole } from '@/utils/session-role'
import { useSessionStore } from '@/stores/session'
import { toastError } from './common'

export function LoginPage() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [authOptions, setAuthOptions] = useState<any>({})
  const [loading, setLoading] = useState('')
  const setSession = useSessionStore((state) => state.setSession)
  useLoad(() => { getAuthOptions().then(setAuthOptions).catch(() => setAuthOptions({})) })
  async function afterLogin() {
    const { user, scope, activeRole } = await loadCurrentUser()
    setSession({ user, scope, activeRole })
    Taro.reLaunch({ url: '/pages/home/index' })
  }
  async function submitPassword() {
    if (!email.trim() || !password) { Taro.showToast({ title: '请输入账号和密码', icon: 'none' }); return }
    setLoading('password')
    try { await loginWithPassword(email.trim(), password); await afterLogin() } catch (err) { toastError(err, '登录失败') } finally { setLoading('') }
  }
  async function submitWechat() {
    setLoading('wechat')
    try { await loginWithWechat(); await afterLogin() } catch (err) { toastError(err, '微信登录失败') } finally { setLoading('') }
  }
  return <AppShell title='CloudPSI 登录' className='page--auth'>
    <View className='panel stack auth-card'>
      <View className='auth-card__head'><Text className='brand-mark'>C</Text><View><Text className='eyebrow'>CloudPSI</Text><Text className='headline'>移动经营作业</Text><Text className='muted'>订货 · 库存 · 审批 · 资产 · 运费</Text></View></View>
      <TextField label='邮箱' value={email} placeholder='name@example.com' onChange={setEmail} />
      <TextField label='密码' value={password} placeholder='请输入密码' onChange={setPassword} />
      <PrimaryButton loading={loading === 'password'} onClick={submitPassword}>登录</PrimaryButton>
      {authOptions.wechat_login_enabled ? <GhostButton loading={loading === 'wechat'} onClick={submitWechat}>微信一键登录</GhostButton> : null}
    </View>
  </AppShell>
}

export function RoleSelectPage() {
  const [user, setUser] = useState<any>(null)
  const [scope, setScope] = useState<any>(null)
  const [roles, setRoles] = useState<string[]>([])
  const setSession = useSessionStore((state) => state.setSession)
  useEffect(() => { const nextUser = storage.getUser(); const nextScope = storage.getScope(); setUser(nextUser); setScope(nextScope); setRoles(availableRoles(nextUser, nextScope)) }, [])
  function choose(role: string) { setActiveRole(role); setSession({ user, scope, activeRole: role }); Taro.reLaunch({ url: '/pages/home/index' }) }
  return <AppShell title='选择身份' className='page--auth'>
    <View className='panel stack auth-card'>
      <Text className='headline'>选择当前身份</Text>
      <Text className='muted'>{user?.email || user?.nickname || '当前账号'}</Text>
      {roles.map((role) => <View key={role} className='role-option' onClick={() => choose(role)}><IconGlyph name='task' className='role-option__icon' /><View className='role-option__main'><Text className='role-option__title'>{roleLabel(role)}</Text><Text className='role-option__code'>{role}</Text></View><Text className='entity__chevron'>›</Text></View>)}
      {roles.length === 0 ? <Text className='muted'>当前账号暂无可用身份，请联系管理员。</Text> : null}
    </View>
  </AppShell>
}
