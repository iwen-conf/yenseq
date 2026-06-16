import React, { useEffect } from 'react'
import Taro from '@tarojs/taro'
import { View } from '@tarojs/components'
import BottomNav from './BottomNav'

export default function AppShell({
  activeTab = 'home',
  children,
  className = '',
  showTab = false,
  title,
}: {
  activeTab?: string
  children: React.ReactNode
  className?: string
  showTab?: boolean
  title?: string
}) {
  useEffect(() => {
    if (title) Taro.setNavigationBarTitle({ title })
  }, [title])

  return (
    <View className={'page ' + (showTab ? 'page--with-tab ' : '') + className}>
      {children}
      {showTab ? <BottomNav active={activeTab} /> : null}
    </View>
  )
}
