import React, { useState } from 'react'
import Taro from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import { AppShell, GhostButton, IconGlyph, PrimaryButton, TextField } from '@/components'
import { go } from './common'

export default function ScanPage() {
  const [code, setCode] = useState('')
  function scanLine(callback: (value: string) => void) { Taro.scanCode({ scanType: ['barCode', 'qrCode'], success: (res) => { const value = res.result || ''; setCode(value); callback(value) }, fail: () => Taro.showToast({ title: '扫码取消或失败', icon: 'none' }) }) }
  const encoded = encodeURIComponent(code)
  const goInventory = () => go('/packages/inventory/index/index?keyword=' + encoded)
  const addToReceive = () => go('/packages/inventory/document-draft/index?type=receive&product=' + encoded)
  const addToCount = () => go('/packages/inventory/document-draft/index?type=count&product=' + encoded)
  const addToAdjust = () => go('/packages/inventory/document-draft/index?type=adjust&product=' + encoded)
  const addToOrder = () => go('/packages/order/draft/index?product_id=' + encoded)
  const addToDamage = () => go('/packages/supply-chain/draft/index?type=damage&product=' + encoded)
  const addToPurchase = () => go('/packages/supply-chain/draft/index?type=purchase&product=' + encoded)
  const goAsset = () => go('/packages/asset/index/index?code=' + encoded)
  return <AppShell title='扫码'>
    <View className='panel stack scan-card'><View className='scan-card__head'><IconGlyph name='scan' className='scan-card__icon' /><View><Text className='eyebrow'>移动识别</Text><Text className='headline'>统一扫码</Text></View></View><TextField label='扫码值' value={code} placeholder='扫码或手动输入' onChange={setCode} /><PrimaryButton onClick={() => scanLine((value) => go('/packages/inventory/index/index?keyword=' + encodeURIComponent(value)))}>扫码查库存</PrimaryButton></View>
    <View className='section panel'><View className='actions'><View className='action action--success' onClick={goInventory}><IconGlyph name='search' className='action__icon' /><Text className='action__label'>查库存</Text></View><View className='action action--success' onClick={addToReceive}><IconGlyph name='shop' className='action__icon' /><Text className='action__label'>采购入库</Text></View><View className='action action--primary' onClick={addToCount}><IconGlyph name='task' className='action__icon' /><Text className='action__label'>盘点</Text></View><View className='action action--warning' onClick={addToAdjust}><IconGlyph name='swap' className='action__icon' /><Text className='action__label'>调整</Text></View><View className='action action--primary' onClick={addToOrder}><IconGlyph name='cart' className='action__icon' /><Text className='action__label'>加入订货</Text></View><View className='action action--warning' onClick={addToDamage}><IconGlyph name='error-circle' className='action__icon' /><Text className='action__label'>报损</Text></View><View className='action action--warning' onClick={addToPurchase}><IconGlyph name='cart' className='action__icon' /><Text className='action__label'>临采</Text></View><View className='action action--neutral' onClick={goAsset}><IconGlyph name='search' className='action__icon' /><Text className='action__label'>查资产</Text></View></View></View>
    <View className='section'><GhostButton onClick={() => scanLine((value) => go('/packages/asset/index/index?code=' + encodeURIComponent(value)))}>扫码查资产</GhostButton></View>
  </AppShell>
}
