import React, { useMemo, useState } from 'react'
import Taro, { useDidShow, useLoad, usePullDownRefresh } from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import { AppShell, AttachmentUploader, Empty, EntityListItem, GhostButton, KeyValue, PrimaryButton, TextAreaField, TextField } from '@/components'
import { create, get, list, resubmit } from '@/services/order-requests'
import * as storage from '@/utils/storage'
import { dateTime, money } from '@/utils/format'
import { firstScopedStoreID } from '@/utils/session-role'
import { go, toastError } from './common'

function emptyForm() { return { store_id: '', remark: '', evidence_attachments: [] as string[], items: [] as any[] } }
function emptyLine(product = '') { return { product_id: product, quantity: 1, unit_price_cents: '', remark: '' } }

export function OrderListPage() {
  const [items, setItems] = useState<any[]>([])
  async function load() { const data = await list({ limit: 50 }).catch(() => ({ items: [] })); setItems(data.items || []) }
  useDidShow(() => { load() })
  usePullDownRefresh(() => { load().finally(() => Taro.stopPullDownRefresh()) })
  return <AppShell title='订货请求' showTab activeTab='order'><View className='panel'><View className='panel__header'><Text className='panel__title'>订货请求</Text><GhostButton onClick={() => go('/packages/order/draft/index')}>新建</GhostButton></View>{items.map((item) => <EntityListItem key={item.id} title={item.no || item.id} subtitle={item.remark || item.store_id || '订货请求'} status={item.status} meta={[money(item.total_amount_cents), dateTime(item.created_at)]} onClick={() => go('/packages/order/detail/index?id=' + item.id)} />)}{items.length === 0 ? <Empty text='暂无订货请求' /> : null}</View></AppShell>
}

export function OrderDetailPage() {
  const [id, setId] = useState('')
  const [detail, setDetail] = useState<any>({})
  useLoad((query) => setId(query.id || ''))
  async function load() { if (id) setDetail(await get(id).catch(() => ({}))) }
  useDidShow(() => { load() })
  async function doResubmit() { try { await resubmit(id); Taro.showToast({ title: '已重新提交', icon: 'success' }); load() } catch (err) { toastError(err, '重新提交失败') } }
  return <AppShell title='订货详情'><View className='panel' style={{ padding: '24px' }}><KeyValue label='单号' value={detail.no || detail.id} /><KeyValue label='状态' value={detail.status} /><KeyValue label='门店' value={detail.store_name || detail.store_id} /><KeyValue label='金额' value={money(detail.total_amount_cents)} /><KeyValue label='备注' value={detail.remark} /><GhostButton onClick={doResubmit}>重新提交</GhostButton></View><View className='section panel'><View className='panel__header'><Text className='panel__title'>商品明细</Text></View>{(detail.items || []).map((line: any, index: number) => <EntityListItem key={index} title={line.product_name || line.product_id} subtitle={'数量 ' + (line.quantity ?? line.qty ?? '-')} meta={[money(line.unit_price_cents)]} />)}{!(detail.items || []).length ? <Empty text='暂无明细' /> : null}</View></AppShell>
}

export function OrderDraftPage() {
  const [form, setForm] = useState<any>(emptyForm())
  const [submitting, setSubmitting] = useState(false)
  const totalCents = useMemo(() => form.items.reduce((sum: number, item: any) => sum + Number(item.quantity || 0) * Number(item.unit_price_cents || 0), 0), [form])
  useLoad((query) => { const draft = storage.get(storage.keys.orderDraft, null); const next = draft || emptyForm(); if (!next.store_id) next.store_id = firstScopedStoreID(); if (query.product_id) next.items.push(emptyLine(decodeURIComponent(query.product_id))); if (next.items.length === 0) next.items.push(emptyLine()); setForm(next) })
  function updateLine(index: number, patch: any) { setForm((current: any) => ({ ...current, items: current.items.map((line: any, i: number) => i === index ? { ...line, ...patch } : line) })) }
  function addLine() { setForm((current: any) => ({ ...current, items: [...current.items, emptyLine()] })) }
  function removeLine(index: number) { setForm((current: any) => ({ ...current, items: current.items.filter((_: any, i: number) => i !== index) })) }
  function scanLine(index: number) { Taro.scanCode({ success: (res) => updateLine(index, { product_id: res.result || '' }), fail: () => Taro.showToast({ title: '扫码取消或失败', icon: 'none' }) }) }
  async function submit() { const validItems = form.items.filter((item: any) => item.product_id && Number(item.quantity) > 0); if (!form.store_id || !validItems.length) { Taro.showToast({ title: '请填写门店和商品', icon: 'none' }); return } setSubmitting(true); try { const res = await create({ ...form, items: validItems.map((item: any) => ({ product_id: item.product_id, product_code: item.product_id, quantity: Number(item.quantity), unit_price_cents: item.unit_price_cents === '' ? undefined : Number(item.unit_price_cents), remark: item.remark || '' })) }); storage.remove(storage.keys.orderDraft); Taro.redirectTo({ url: '/packages/order/detail/index?id=' + res.id }) } catch (err) { toastError(err, '提交失败') } finally { setSubmitting(false) } }
  return <AppShell title='新建订货'><View className='panel stack' style={{ padding: '24px' }}><TextField label='门店' value={form.store_id} onChange={(value) => setForm({ ...form, store_id: value })} /><TextAreaField label='备注' value={form.remark} onChange={(value) => setForm({ ...form, remark: value })} /><AttachmentUploader value={form.evidence_attachments} onChange={(value) => setForm({ ...form, evidence_attachments: value })} /></View><View className='section panel'><View className='panel__header'><Text className='panel__title'>商品明细</Text><GhostButton onClick={addLine}>添加</GhostButton></View>{form.items.map((line: any, index: number) => <View key={index} style={{ padding: '24px', borderBottom: '1px solid #edf2f7' }}><TextField label='商品 ID / 扫码值' value={line.product_id} onChange={(value) => updateLine(index, { product_id: value })} /><View className='row'><GhostButton onClick={() => scanLine(index)}>扫码</GhostButton><GhostButton danger onClick={() => removeLine(index)}>删除</GhostButton></View><View className='grid2'><TextField label='数量' value={line.quantity} type='number' onChange={(value) => updateLine(index, { quantity: value })} /><TextField label='单价(分)' value={line.unit_price_cents} type='number' onChange={(value) => updateLine(index, { unit_price_cents: value })} /></View><TextField label='行备注' value={line.remark} onChange={(value) => updateLine(index, { remark: value })} /></View>)}</View><View className='submit-bar'><View className='submit-bar__summary'><Text>共 {form.items.length} 行</Text><Text>{money(totalCents)}</Text></View><PrimaryButton loading={submitting} onClick={submit}>提交</PrimaryButton></View></AppShell>
}
