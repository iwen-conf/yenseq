import React, { useMemo } from 'react'
import Taro from '@tarojs/taro'
import { Text, View } from '@tarojs/components'
import * as storage from '@/utils/storage'
import { visibleTabs } from '@/utils/session-role'
import IconGlyph from './IconGlyph'

export default function BottomNav({ active = 'home' }: { active?: string }) {
  const items = useMemo(() => {
    const role = storage.get(storage.keys.activeRole, storage.getUser()?.role || '')
    return visibleTabs(role)
  }, [active])

  return (
    <View className='bottom-nav'>
      {items.map((item) => {
        const activeClass = item.value === active ? 'bottom-nav__item--active' : ''
        return (
          <View
            key={item.value}
            className={'bottom-nav__item ' + activeClass}
            onClick={() => item.value !== active && Taro.navigateTo({ url: item.url })}
          >
            <IconGlyph name={item.icon} className='bottom-nav__icon' />
            <Text className='bottom-nav__label'>{item.label}</Text>
          </View>
        )
      })}
    </View>
  )
}
