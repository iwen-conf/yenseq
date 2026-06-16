import React from 'react'
import { Text, View } from '@tarojs/components'
import StatusBadge from './StatusBadge'
export default function EntityListItem(props: { title?: any; subtitle?: any; status?: string; meta?: any[]; onClick?: () => void }) { const meta = (props.meta || []).filter(Boolean); return <View className='entity' onClick={props.onClick}><View className='entity__main'><View className='entity__title-row'><Text className='entity__title'>{props.title || '-'}</Text><StatusBadge status={props.status} /></View>{props.subtitle ? <Text className='entity__subtitle'>{props.subtitle}</Text> : null}{meta.length ? <View className='entity__meta'>{meta.map((item) => <Text key={String(item)}>{String(item)}</Text>)}</View> : null}</View><Text className='entity__chevron'>›</Text></View> }
