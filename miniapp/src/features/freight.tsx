import React, { useState } from 'react'
import Taro, { useDidShow, useLoad, usePullDownRefresh } from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import {
  AppShell,
  AttachmentUploader,
  Empty,
  EntityListItem,
  GhostButton,
  KeyValue,
  PrimaryButton,
  TextAreaField,
  TextField,
} from '@/components'
import {
  createFreightRecord,
  deleteFreightRecord,
  getFreightRecord,
  listFreightRecords,
  markFreightRecordPaid,
  updateFreightRecord,
} from '@/services/freight'
import { dateTime, money, statusText } from '@/utils/format'
import { go, previewImage, toastError } from './common'

function emptyForm() {
  return {
    biz_type: '',
    biz_id: '',
    carrier_name: '',
    tracking_no: '',
    amount_cents: '',
    payment_status: 'unpaid',
    remark: '',
    attachment_url: '',
    evidence_attachments: [] as string[],
  }
}

function bizTypeText(type: string) {
  const map: Record<string, string> = {
    order_request: '订货单',
    purchase_inbound: '采购入库',
    store_transfer: '门店调拨',
    shipment: '发运单',
  }
  return map[String(type || '').toLowerCase()] || type || '业务单'
}

function businessText(item: any) {
  return bizTypeText(item.biz_type) + (item.biz_id ? ' / ' + item.biz_id : '')
}

export function FreightListPage() {
  const [paymentStatus, setPaymentStatus] = useState('')
  const [items, setItems] = useState<any[]>([])

  async function load() {
    const data = await listFreightRecords({ payment_status: paymentStatus, limit: 50 }).catch(() => ({ items: [] }))
    setItems(data.items || [])
  }

  useDidShow(() => { load() })
  usePullDownRefresh(() => { load().finally(() => Taro.stopPullDownRefresh()) })

  return (
    <AppShell title='运费台账'>
      <View className='panel'>
        <View className='list-filter'>
          <Text className={'filter-pill ' + (!paymentStatus ? 'filter-pill--active' : '')} onClick={() => setPaymentStatus('')}>全部</Text>
          <Text className={'filter-pill ' + (paymentStatus === 'unpaid' ? 'filter-pill--active' : '')} onClick={() => setPaymentStatus('unpaid')}>未付款</Text>
          <Text className={'filter-pill ' + (paymentStatus === 'paid' ? 'filter-pill--active' : '')} onClick={() => setPaymentStatus('paid')}>已付款</Text>
        </View>
        <View className='panel__header'>
          <Text className='panel__title'>运费台账</Text>
          <GhostButton onClick={() => go('/packages/freight/form/index')}>新建</GhostButton>
        </View>
        {items.map((item) => (
          <EntityListItem
            key={item.id}
            title={item.no || item.carrier_name || item.id}
            subtitle={businessText(item)}
            status={item.payment_status}
            meta={[money(item.amount_cents), statusText(item.payment_status), dateTime(item.created_at)]}
            onClick={() => go('/packages/freight/detail/index?id=' + item.id)}
          />
        ))}
        {items.length === 0 ? <Empty text='暂无运费记录' /> : null}
      </View>
    </AppShell>
  )
}

export function FreightFormPage() {
  const [id, setId] = useState('')
  const [form, setForm] = useState<any>(emptyForm())
  const [saving, setSaving] = useState(false)

  useLoad((query) => {
    setId(query.id || '')
    if (query.id) {
      getFreightRecord(query.id)
        .then((data) => setForm({
          ...emptyForm(),
          ...data,
          evidence_attachments: data.evidence_attachments || (data.attachment_url ? [data.attachment_url] : []),
        }))
        .catch(() => null)
    }
  })

  async function save() {
    setSaving(true)
    try {
      const payload = {
        ...form,
        amount_cents: Number(form.amount_cents || 0),
        attachment_url: form.attachment_url || form.evidence_attachments?.[0] || '',
      }
      const res = id ? await updateFreightRecord(id, payload) : await createFreightRecord(payload)
      Taro.redirectTo({ url: '/packages/freight/detail/index?id=' + (id || res.id) })
    } catch (err) {
      toastError(err, '保存运费失败')
    } finally {
      setSaving(false)
    }
  }

  return (
    <AppShell title='运费登记'>
      <View className='panel stack' style={{ padding: '24px' }}>
        <TextField
          label='业务类型'
          value={form.biz_type}
          placeholder='订货、调拨或发运'
          onChange={(value) => setForm({ ...form, biz_type: value })}
        />
        <TextField
          label='业务单号'
          value={form.biz_id}
          placeholder='关联单据 ID 或单号'
          onChange={(value) => setForm({ ...form, biz_id: value })}
        />
        <TextField label='物流商' value={form.carrier_name} onChange={(value) => setForm({ ...form, carrier_name: value })} />
        <TextField label='运单号' value={form.tracking_no} onChange={(value) => setForm({ ...form, tracking_no: value })} />
        <TextField label='金额(分)' value={form.amount_cents} type='number' onChange={(value) => setForm({ ...form, amount_cents: value })} />
        <TextAreaField label='备注' value={form.remark} onChange={(value) => setForm({ ...form, remark: value })} />
        <AttachmentUploader
          value={form.evidence_attachments}
          onChange={(value) => setForm({ ...form, evidence_attachments: value, attachment_url: value[0] || '' })}
        />
        <PrimaryButton loading={saving} onClick={save}>保存运费</PrimaryButton>
      </View>
    </AppShell>
  )
}

export function FreightDetailPage() {
  const [id, setId] = useState('')
  const [detail, setDetail] = useState<any>({})

  useLoad((query) => setId(query.id || ''))

  async function load() {
    if (id) setDetail(await getFreightRecord(id).catch(() => ({})))
  }

  useDidShow(() => { load() })

  async function markPaid() {
    try {
      await markFreightRecordPaid(id)
      Taro.showToast({ title: '标记已付款', icon: 'success' })
      load()
    } catch (err) {
      toastError(err, '标记失败')
    }
  }

  async function remove() {
    try {
      await deleteFreightRecord(id)
      Taro.showToast({ title: '删除运费', icon: 'success' })
      Taro.navigateBack()
    } catch (err) {
      toastError(err, '删除失败')
    }
  }

  const attachments = [detail.attachment_url, ...(detail.evidence_attachments || [])].filter(Boolean)

  return (
    <AppShell title='运费详情'>
      <View className='panel stack' style={{ padding: '24px' }}>
        <KeyValue label='单号' value={detail.no || detail.id} />
        <KeyValue label='关联业务' value={businessText(detail)} />
        <KeyValue label='物流商' value={detail.carrier_name} />
        <KeyValue label='运单号' value={detail.tracking_no} />
        <KeyValue label='金额' value={money(detail.amount_cents)} />
        <KeyValue label='付款状态' value={statusText(detail.payment_status)} />
        <KeyValue label='附件' value={attachments.length ? attachments.length + ' 个' : '-'} />
        <KeyValue label='创建时间' value={dateTime(detail.created_at)} />
        <View className='row'>
          <GhostButton onClick={() => go('/packages/freight/form/index?id=' + id)}>编辑</GhostButton>
          <PrimaryButton onClick={markPaid}>标记已付款</PrimaryButton>
          <GhostButton danger onClick={remove}>删除运费</GhostButton>
          {attachments.length ? <GhostButton onClick={() => previewImage(attachments)}>附件回看</GhostButton> : null}
        </View>
      </View>
    </AppShell>
  )
}
