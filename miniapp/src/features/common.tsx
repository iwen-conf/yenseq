import Taro from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import React from 'react'
import { extractMessage } from '@/services/request'

export function go(url: string) { Taro.navigateTo({ url }) }
export function redirect(url: string) { Taro.redirectTo({ url }) }
export function toastError(err: any, fallback: string) { Taro.showToast({ title: extractMessage(err, fallback), icon: 'none' }) }
export function unwrapItems(data: any) { return Array.isArray(data) ? data : data?.items || [] }
export function getID(query: any) { return decodeURIComponent(query?.id || '') }
export function previewImage(urls: any[], current?: any) { const list = (urls || []).filter(Boolean).map(String); if (list.length) Taro.previewImage({ urls: list, current: String(current || list[0]) }) }
export function SectionHeader({ title, hint, action }: { title: string; hint?: string; action?: React.ReactNode }) { return <View className='panel__header'><View><Text className='panel__title'>{title}</Text>{hint ? <Text className='panel__hint'>{hint}</Text> : null}</View>{action}</View> }
