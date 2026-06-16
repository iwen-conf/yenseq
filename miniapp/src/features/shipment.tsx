import React, { useState } from 'react'
import Taro, { useDidShow, usePullDownRefresh } from '@tarojs/taro'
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
import { allocateShipment, getShipment, listShipments, receiveShipment, shipShipment } from '@/services/shipments'
import { dateTime, statusText } from '@/utils/format'
import { previewImage, toastError } from './common'

type ShipmentAction = '' | 'allocate' | 'ship' | 'receive'

function emptyForm(item: any = {}) {
  return {
    carrier: item.carrier || '',
    tracking_no: item.tracking_no || '',
    remark: item.remark || '',
    received_package_count: item.received_package_count || '',
    receipt_variance: item.receipt_variance || '',
    receipt_attachments: item.receipt_attachments || [],
  }
}

function bizText(type: string) {
  const map: Record<string, string> = {
    order_request: '订货发运',
    store_transfer: '门店调拨',
  }
  return map[String(type || '').toLowerCase()] || type || '发运单'
}

function routeText(item: any) {
  const from = item.from_store_name || item.from_store_id || '总部/仓配'
  const to = item.to_store_name || item.to_store_id || '收货门店'
  return from + ' -> ' + to
}

function logisticsText(item: any) {
  const carrier = item.carrier || '未填写物流'
  const tracking = item.tracking_no ? ' / ' + item.tracking_no : ''
  return carrier + tracking
}

function isAllocating(item: any) {
  return String(item?.status || '').toLowerCase() === 'allocating'
}

function isShipped(item: any) {
  return String(item?.status || '').toLowerCase() === 'shipped'
}

export default function ShipmentPage() {
  const [items, setItems] = useState<any[]>([])
  const [current, setCurrent] = useState<any>(null)
  const [form, setForm] = useState<any>(emptyForm())
  const [loading, setLoading] = useState<ShipmentAction>('')

  async function load() {
    const data = await listShipments({ limit: 30 }).catch(() => ({ items: [] }))
    setItems(data.items || [])
  }

  useDidShow(() => { load() })
  usePullDownRefresh(() => { load().finally(() => Taro.stopPullDownRefresh()) })

  async function open(item: any) {
    const data = await getShipment(item.id).catch(() => item)
    setCurrent(data)
    setForm(emptyForm(data))
  }

  async function act(kind: ShipmentAction) {
    if (!current?.id || !kind) return
    if (kind === 'receive' && Number(form.received_package_count || 0) < 0) {
      Taro.showToast({ title: '实收件数不能为负数', icon: 'none' })
      return
    }

    setLoading(kind)
    try {
      if (kind === 'allocate') {
        await allocateShipment(current.id, {
          carrier: form.carrier,
          tracking_no: form.tracking_no,
          remark: form.remark,
        })
      }
      if (kind === 'ship') {
        await shipShipment(current.id, {
          carrier: form.carrier,
          tracking_no: form.tracking_no,
          remark: form.remark,
        })
      }
      if (kind === 'receive') {
        await receiveShipment(current.id, {
          received_package_count: Number(form.received_package_count || 0),
          receipt_variance: form.receipt_variance,
          receipt_attachments: form.receipt_attachments,
        })
      }
      Taro.showToast({ title: '已处理', icon: 'success' })
      await load()
      await open(current)
    } catch (err) {
      toastError(err, '处理失败')
    } finally {
      setLoading('')
    }
  }

  const canShip = isAllocating(current)
  const canReceive = isShipped(current)
  const attachments = form.receipt_attachments || []

  return (
    <AppShell title='发运收货'>
      <View className='panel'>
        <View className='panel__header'>
          <View>
            <Text className='panel__title'>发运收货</Text>
            <Text className='panel__hint'>共 {items.length} 张待处理单据</Text>
          </View>
        </View>
        {items.map((item) => (
          <EntityListItem
            key={item.id}
            title={item.no || item.id}
            subtitle={routeText(item)}
            status={item.status}
            meta={[bizText(item.biz_type), logisticsText(item), dateTime(item.created_at)]}
            onClick={() => open(item)}
          />
        ))}
        {items.length === 0 ? <Empty text='暂无发运单' /> : null}
      </View>

      {current ? (
        <View className='section panel shipment-detail'>
          <View className='panel__header'>
            <View>
              <Text className='panel__title'>{current.no || current.id}</Text>
              <Text className='panel__hint'>{bizText(current.biz_type)} · {statusText(current.status)}</Text>
            </View>
          </View>

          <View className='shipment-route'>
            <Text className='shipment-route__label'>发货方</Text>
            <Text className='shipment-route__value'>{current.from_store_name || current.from_store_id || '总部/仓配'}</Text>
            <Text className='shipment-route__arrow'>→</Text>
            <Text className='shipment-route__label'>收货方</Text>
            <Text className='shipment-route__value'>{current.to_store_name || current.to_store_id || '-'}</Text>
          </View>

          <View className='shipment-grid'>
            <KeyValue label='物流公司' value={current.carrier || '未填写'} />
            <KeyValue label='物流单号' value={current.tracking_no || '未填写'} />
            <KeyValue label='发运时间' value={dateTime(current.shipped_at)} />
            <KeyValue label='收货时间' value={dateTime(current.received_at)} />
          </View>

          <View className='shipment-form'>
            <Text className='shipment-form__title'>发运信息</Text>
            <TextField
              label='物流公司'
              value={form.carrier}
              placeholder='承运商或自配送'
              onChange={(value) => setForm({ ...form, carrier: value })}
            />
            <TextField
              label='物流单号'
              value={form.tracking_no}
              placeholder='运单号、车牌号或交接单号'
              onChange={(value) => setForm({ ...form, tracking_no: value })}
            />
            <TextAreaField
              label='发运备注'
              value={form.remark}
              placeholder='装车、温控或交接备注'
              onChange={(value) => setForm({ ...form, remark: value })}
            />
            <View className='shipment-actions'>
              <GhostButton loading={loading === 'allocate'} disabled={!canShip || Boolean(loading)} onClick={() => act('allocate')}>
                保存分配
              </GhostButton>
              <PrimaryButton loading={loading === 'ship'} disabled={!canShip || Boolean(loading)} onClick={() => act('ship')}>
                确认发运
              </PrimaryButton>
            </View>
          </View>

          <View className='shipment-form'>
            <Text className='shipment-form__title'>收货确认</Text>
            <TextField
              label='实收件数'
              value={form.received_package_count}
              type='number'
              placeholder='0'
              onChange={(value) => setForm({ ...form, received_package_count: value })}
            />
            <TextAreaField
              label='差异说明'
              value={form.receipt_variance}
              placeholder='短少、破损或其他异常'
              onChange={(value) => setForm({ ...form, receipt_variance: value })}
            />
            <AttachmentUploader
              title='收货留证'
              value={attachments}
              onChange={(value) => setForm({ ...form, receipt_attachments: value })}
            />
            <View className='shipment-actions'>
              {attachments.length ? <GhostButton onClick={() => previewImage(attachments)}>预览附件</GhostButton> : null}
              <PrimaryButton loading={loading === 'receive'} disabled={!canReceive || Boolean(loading)} onClick={() => act('receive')}>
                确认收货
              </PrimaryButton>
            </View>
          </View>
        </View>
      ) : (
        <View className='section panel'>
          <Empty text='暂无选中的发运单' />
        </View>
      )}
    </AppShell>
  )
}
