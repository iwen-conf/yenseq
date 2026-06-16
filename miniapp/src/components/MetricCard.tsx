import React from 'react'
import { Text, View } from '@tarojs/components'
import IconGlyph from './IconGlyph'

export default function MetricCard({
  hint,
  icon,
  label,
  value,
}: {
  hint?: string
  icon?: string
  label: string
  value: any
}) {
  return (
    <View className='metric-card'>
      <View className='metric-card__top'>
        <Text className='metric-card__label'>{label}</Text>
        {icon ? <IconGlyph name={icon} className='metric-card__icon' /> : null}
      </View>
      <Text className='metric-card__value'>{value ?? '-'}</Text>
      {hint ? <Text className='metric-card__hint'>{hint}</Text> : null}
    </View>
  )
}
