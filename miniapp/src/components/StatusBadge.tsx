import React from 'react'
import { Text } from '@tarojs/components'
import { statusText } from '@/utils/format'
function tone(status?: string) { const normalized = String(status || '').toLowerCase(); if (['approved', 'received', 'active', 'completed', 'paid', 'in_stock', 'returned'].includes(normalized)) return 'success'; if (['rejected', 'cancelled', 'canceled', 'inactive', 'retired'].includes(normalized)) return 'danger'; if (['pending', 'pending_review', 'submitted', 'allocating', 'shipped', 'allocated', 'unpaid', 'under_repair'].includes(normalized)) return 'warning'; return 'primary' }
export default function StatusBadge({ status }: { status?: string }) { return status ? <Text className={'badge badge--' + tone(status)}>{statusText(status)}</Text> : null }
