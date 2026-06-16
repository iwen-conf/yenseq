import React from 'react'
import { Button, Input, Text, Textarea, View } from '@tarojs/components'

interface FieldProps { label: string; value?: any; placeholder?: string; type?: 'text' | 'number' | 'idcard' | 'digit'; onChange: (value: string) => void }
export function TextField({ label, value, placeholder, type = 'text', onChange }: FieldProps) { return <View className='field'><Text className='field__label'>{label}</Text><Input className='input' value={String(value ?? '')} type={type as any} placeholder={placeholder || ''} onInput={(event) => onChange(event.detail.value)} /></View> }
export function TextAreaField({ label, value, placeholder, onChange }: FieldProps) { return <View className='field'><Text className='field__label'>{label}</Text><Textarea className='textarea' value={String(value ?? '')} placeholder={placeholder || ''} autoHeight onInput={(event) => onChange(event.detail.value)} /></View> }
export function PrimaryButton(props: { children: React.ReactNode; onClick?: () => void; loading?: boolean; disabled?: boolean; className?: string }) { return <Button className={'btn btn--primary ' + (props.className || '')} loading={props.loading} disabled={props.disabled} onClick={props.onClick}>{props.children}</Button> }
export function GhostButton(props: { children: React.ReactNode; onClick?: () => void; loading?: boolean; disabled?: boolean; danger?: boolean; className?: string }) { return <Button className={'btn ' + (props.danger ? 'btn--danger ' : 'btn--ghost ') + (props.className || '')} loading={props.loading} disabled={props.disabled} onClick={props.onClick}>{props.children}</Button> }
export function Empty({ text = '暂无数据' }: { text?: string }) { return <View className='empty'><Text>{text}</Text></View> }
export function KeyValue({ label, value }: { label: string; value?: any }) { return <View className='kv'><Text className='kv__label'>{label}</Text><Text className='kv__value'>{value ?? '-'}</Text></View> }
