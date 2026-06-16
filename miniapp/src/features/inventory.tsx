import React, { useMemo, useState } from 'react'
import Taro, { useDidShow, useLoad, usePullDownRefresh } from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import { AppShell, AttachmentUploader, Empty, EntityListItem, GhostButton, KeyValue, PrimaryButton, TextAreaField, TextField } from '@/components'
import { listInventory, listMovements } from '@/services/inventory'
import { cancelInventoryDocument, createInventoryDocument, getInventoryDocument, inventoryDocumentConfig, inventoryDocumentTypes, listInventoryDocuments, submitInventoryDocument, workflowTasksForInventoryDocument } from '@/services/inventory-documents'
import { listProducts } from '@/services/master-data'
import * as storage from '@/utils/storage'
import { dateTime, money, stockMovementTypeText } from '@/utils/format'
import { go, previewImage, toastError } from './common'

const inventoryFeatureLabels = ['采购入库', '库存盘点', '库存调整']

function emptyLine(type: string, productRef = '') { return { product_ref: productRef, product_id: '', product_code: productRef, product_name: productRef, quantity: type === 'adjust' ? '' : 1, unit_price_cents: '' } }
function emptyForm(type: string) { return { supplier_name: '', reason: type === 'adjust' ? '库存调整' : '', remark: '', evidence_attachments: [] as string[], lines: [emptyLine(type)] } }

export function InventoryIndexPage() {
  const [inventory, setInventory] = useState<any[]>([])
  const [movements, setMovements] = useState<any[]>([])
  const [keyword, setKeyword] = useState('')
  useLoad((query) => setKeyword(decodeURIComponent(query.keyword || '')))
  async function load() { const [stock, flow] = await Promise.all([listInventory({ keyword, limit: 50 }).catch(() => ({ items: [] })), listMovements({ keyword, limit: 20 }).catch(() => ({ items: [] }))]); setInventory(stock.items || []); setMovements(flow.items || []) }
  useDidShow(() => { load() })
  usePullDownRefresh(() => { load().finally(() => Taro.stopPullDownRefresh()) })
  return <AppShell title='库存' showTab activeTab='inventory'><View className='panel stack' style={{ padding: '20px' }}><TextField label='商品/仓库关键词' value={keyword} onChange={setKeyword} /><PrimaryButton onClick={load}>查询</PrimaryButton></View><View className='section panel'><View className='actions'>{inventoryDocumentTypes().map((cfg: any) => <View key={cfg.type} className='action action--primary' onClick={() => go('/packages/inventory/document-draft/index?type=' + cfg.type)}><Text>{cfg.title}</Text></View>)}<View className='action action--neutral' onClick={() => go('/packages/inventory/document-list/index')}><Text>库存单据</Text></View></View></View><View className='section panel'><View className='panel__header'><Text className='panel__title'>本店库存</Text></View>{inventory.map((item) => <EntityListItem key={item.id || item.product_id} title={item.product_name || item.sku_name || item.product_id} subtitle={item.warehouse_name || item.warehouse_id} meta={['现存 ' + (item.on_hand_qty ?? item.quantity ?? item.qty ?? 0)]} />)}{inventory.length === 0 ? <Empty text='暂无库存' /> : null}</View><View className='section panel'><View className='panel__header'><Text className='panel__title'>最近流水</Text></View>{movements.map((item) => <EntityListItem key={item.id} title={item.doc_no || item.id} subtitle={stockMovementTypeText(item.movement_type)} meta={[item.product_name || item.product_id, dateTime(item.created_at)]} onClick={() => go('/packages/inventory/movement-detail/index?payload=' + encodeURIComponent(JSON.stringify(item)))} />)}{movements.length === 0 ? <Empty text='暂无库存流水' /> : null}</View></AppShell>
}

export function InventoryDocumentListPage() {
  const [type, setType] = useState('receive')
  const [items, setItems] = useState<any[]>([])
  useLoad((query) => setType(query.type || 'receive'))
  async function load() { const data = await listInventoryDocuments(type, { limit: 50 }).catch(() => ({ items: [] })); setItems(data.items || []) }
  useDidShow(() => { load() })
  usePullDownRefresh(() => { load().finally(() => Taro.stopPullDownRefresh()) })
  const cfg = inventoryDocumentConfig(type)
  return <AppShell title={cfg.listTitle}><View className='panel'><View className='list-filter'>{inventoryDocumentTypes().map((item: any) => <Text key={item.type} className={'filter-pill ' + (item.type === type ? 'filter-pill--active' : '')} onClick={() => setType(item.type)}>{item.listTitle}</Text>)}</View><View className='panel__header'><Text className='panel__title'>{cfg.listTitle}</Text><GhostButton onClick={() => go('/packages/inventory/document-draft/index?type=' + type)}>新建</GhostButton></View>{items.map((item) => <EntityListItem key={item.id} title={item.no || item.doc_no || item.id} subtitle={item.remark || item.reason || cfg.title} status={item.status} meta={[dateTime(item.created_at)]} onClick={() => go('/packages/inventory/document-detail/index?type=' + type + '&id=' + item.id)} />)}{items.length === 0 ? <Empty text='暂无单据' /> : null}</View></AppShell>
}

export function InventoryDocumentDraftPage() {
  const [type, setType] = useState('receive')
  const [form, setForm] = useState<any>(emptyForm('receive'))
  const [submittingMode, setSubmittingMode] = useState('')
  const cfg = inventoryDocumentConfig(type)
  const validItems = useMemo(() => form.lines.filter((line: any) => String(line.product_ref || line.product_id || line.product_code || line.product_name || '').trim() && Number(line.quantity) !== 0), [form])
  const totalText = cfg.needsPrice ? money(validItems.reduce((sum: number, line: any) => sum + Number(line.quantity || 0) * Number(line.unit_price_cents || 0), 0)) : cfg.title
  useLoad((query) => { const nextType = query.type || 'receive'; const nextCfg = inventoryDocumentConfig(nextType); const draft = storage.get(nextCfg.draftKey, null); const nextForm = draft || emptyForm(nextType); const productRef = decodeURIComponent(query.product || query.product_id || ''); if (productRef) Object.assign(nextForm.lines[0], { product_ref: productRef, product_code: productRef, product_name: productRef }); setType(nextType); setForm(nextForm) })
  function updateLine(index: number, patch: any) { setForm((current: any) => ({ ...current, lines: current.lines.map((line: any, currentIndex: number) => currentIndex === index ? { ...line, ...patch } : line) })) }
  function scanLine(index: number) { Taro.scanCode({ success: (res) => { const value = res.result || ''; updateLine(index, { product_ref: value, product_code: value, product_name: value }) }, fail: () => Taro.showToast({ title: '扫码取消或失败', icon: 'none' }) }) }
  async function matchLine(index: number) { const line = form.lines[index]; const keyword = String(line.product_ref || line.product_name || '').trim(); if (!keyword) return; try { const products = await listProducts({ keyword, limit: 8 }); const product = products[0]; if (product) updateLine(index, { product_id: product.id, product_code: product.sku_code || product.code || '', product_name: product.name, product_ref: product.name }) } catch (err) { toastError(err, '商品匹配失败') } }
  function addLine() { setForm((current: any) => ({ ...current, lines: [...current.lines, emptyLine(type)] })) }
  function removeLine(index: number) { setForm((current: any) => ({ ...current, lines: current.lines.filter((_: any, currentIndex: number) => currentIndex !== index) })) }
  function saveLocal() { storage.set(cfg.draftKey, form); Taro.showToast({ title: '已暂存', icon: 'success' }) }
  async function confirmRemote(shouldSubmit: boolean) { if (!validItems.length) { Taro.showToast({ title: '请添加有效商品', icon: 'none' }); return } setSubmittingMode(shouldSubmit ? 'submit' : 'draft'); try { const payload = { ...form, items: validItems.map((line: any) => ({ product_id: line.product_id, product_code: line.product_code || line.product_ref, product_name: line.product_name || line.product_ref, quantity: Number(line.quantity), unit_price_cents: line.unit_price_cents === '' ? undefined : Number(line.unit_price_cents) })) }; const created = await createInventoryDocument(type, payload); if (shouldSubmit) await submitInventoryDocument(type, created.id); storage.remove(cfg.draftKey); Taro.redirectTo({ url: '/packages/inventory/document-detail/index?type=' + type + '&id=' + created.id }) } catch (err) { toastError(err, '保存失败') } finally { setSubmittingMode('') } }
  return <AppShell title={cfg.title}><View className='panel stack' style={{ padding: '24px' }}><Text className='headline'>{cfg.title}</Text>{cfg.needsSupplier ? <TextField label='供应商' value={form.supplier_name} onChange={(value) => setForm({ ...form, supplier_name: value })} /> : null}{cfg.needsReason ? <TextField label='调整原因' value={form.reason} onChange={(value) => setForm({ ...form, reason: value })} /> : null}<TextAreaField label='备注' value={form.remark} onChange={(value) => setForm({ ...form, remark: value })} /><AttachmentUploader value={form.evidence_attachments} onChange={(value) => setForm({ ...form, evidence_attachments: value })} /></View><View className='section panel'><View className='panel__header'><View><Text className='panel__title'>商品明细</Text><Text className='panel__hint'>{cfg.quantityHint}</Text></View><GhostButton onClick={addLine}>添加</GhostButton></View>{form.lines.map((line: any, index: number) => <View key={index} style={{ padding: '24px', borderBottom: '1px solid #edf2f7' }}><TextField label='商品' value={line.product_ref} onChange={(value) => updateLine(index, { product_ref: value, product_code: value })} /><View className='row'><GhostButton onClick={() => scanLine(index)}>扫码</GhostButton><GhostButton onClick={() => matchLine(index)}>匹配</GhostButton><GhostButton danger onClick={() => removeLine(index)}>删除</GhostButton></View><TextField label={cfg.quantityLabel} value={line.quantity} type='number' onChange={(value) => updateLine(index, { quantity: value })} />{cfg.needsPrice ? <TextField label='单价(分)' value={line.unit_price_cents} type='number' onChange={(value) => updateLine(index, { unit_price_cents: value })} /> : null}</View>)}</View><View className='submit-bar'><View className='submit-bar__summary'><Text>{validItems.length} / {form.lines.length} 行有效</Text><Text>{totalText}</Text></View><View className='submit-bar__actions'><GhostButton onClick={saveLocal}>暂存</GhostButton><GhostButton loading={submittingMode === 'draft'} onClick={() => confirmRemote(false)}>保存草稿</GhostButton><PrimaryButton loading={submittingMode === 'submit'} onClick={() => confirmRemote(true)}>提交审核</PrimaryButton></View></View></AppShell>
}

export function InventoryDocumentDetailPage() {
  const [type, setType] = useState('receive')
  const [id, setId] = useState('')
  const [detail, setDetail] = useState<any>({})
  const [tasks, setTasks] = useState<any[]>([])
  useLoad((query) => { setType(query.type || 'receive'); setId(query.id || '') })
  async function load() { if (!id) return; const [doc, taskData] = await Promise.all([getInventoryDocument(type, id), workflowTasksForInventoryDocument(type, id).catch(() => ({ items: [] }))]); setDetail(doc || {}); setTasks(taskData.items || taskData || []) }
  useDidShow(() => { load() })
  usePullDownRefresh(() => { load().finally(() => Taro.stopPullDownRefresh()) })
  async function submitDoc() { try { await submitInventoryDocument(type, id); Taro.showToast({ title: '已提交', icon: 'success' }); load() } catch (err) { toastError(err, '提交失败') } }
  async function cancelDoc() { try { await cancelInventoryDocument(type, id); Taro.showToast({ title: '已取消', icon: 'success' }); load() } catch (err) { toastError(err, '取消失败') } }
  const attachments = detail.evidence_attachments || detail.attachments || []
  return <AppShell title='库存单据详情'><View className='panel' style={{ padding: '24px' }}><KeyValue label='单号' value={detail.no || detail.doc_no || detail.id} /><KeyValue label='状态' value={detail.status} /><KeyValue label='备注' value={detail.remark || detail.reason} /><KeyValue label='创建时间' value={dateTime(detail.created_at)} /><View className='row'><GhostButton onClick={submitDoc}>提交审核</GhostButton><GhostButton danger onClick={cancelDoc}>取消</GhostButton>{attachments.length ? <GhostButton onClick={() => previewImage(attachments)}>附件</GhostButton> : null}</View></View><View className='section panel'><View className='panel__header'><Text className='panel__title'>明细</Text></View>{(detail.items || detail.lines || []).map((line: any, index: number) => <EntityListItem key={index} title={line.product_name || line.product_code || line.product_id} subtitle={'数量 ' + (line.quantity ?? line.qty ?? line.count_qty ?? line.qty_delta ?? '-')} meta={[money(line.unit_price_cents)]} />)}{!(detail.items || detail.lines || []).length ? <Empty text='暂无明细' /> : null}</View><View className='section panel'><View className='panel__header'><Text className='panel__title'>审批记录</Text></View>{tasks.map((task) => <EntityListItem key={task.id} title={task.node_name || task.node || task.action} subtitle={task.assignee_name || task.assignee_id} status={task.status} meta={[dateTime(task.created_at)]} />)}{tasks.length === 0 ? <Empty text='暂无审批记录' /> : null}</View></AppShell>
}

export function MovementDetailPage() {
  const [movement, setMovement] = useState<any>({})
  useLoad((query) => { try { setMovement(query.payload ? JSON.parse(decodeURIComponent(query.payload)) : query) } catch { setMovement(query) } })
  return <AppShell title='库存流水详情'><View className='panel' style={{ padding: '24px' }}><KeyValue label='来源单据' value={movement.doc_no || movement.source_doc_no || movement.biz_id} /><KeyValue label='类型' value={stockMovementTypeText(movement.movement_type)} /><KeyValue label='商品' value={movement.product_name || movement.product_id} /><KeyValue label='仓库' value={movement.warehouse_name || movement.warehouse_id} /><KeyValue label='qty_delta' value={movement.qty_delta ?? movement.quantity ?? movement.qty} /><KeyValue label='unit_cost_cents' value={movement.unit_cost_cents} /><KeyValue label='时间' value={dateTime(movement.created_at)} /></View></AppShell>
}
