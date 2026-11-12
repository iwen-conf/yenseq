import { act, renderHook } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AxiosError, AxiosHeaders, type AxiosAdapter, type InternalAxiosRequestConfig } from 'axios'
import type { PropsWithChildren } from 'react'
import { afterEach, describe, expect, it } from 'vitest'

import { api } from '@/lib/api/client'
import { useCreateDocumentMutation, useDocumentActionMutation } from './documents'

const originalAdapter = api.defaults.adapter
const payload = {
  supplier_name: 'Recovery supplier',
  remark: '',
  occurred_at: '',
  lines: [{ product_name: 'Recovery SKU', qty: 5, unit_price_cents: 1000 }],
}

afterEach(() => {
  if (originalAdapter === undefined) delete api.defaults.adapter
  else api.defaults.adapter = originalAdapter
})

function wrapper({ children }: PropsWithChildren) {
  const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } })
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>
}

function response(config: InternalAxiosRequestConfig) {
  return {
    config,
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(),
    data: { success: true, data: { id: 'original', no: 'PI-original' } },
  }
}

describe('purchase response recovery', () => {
  it.each(['create', 'submit', 'approve', 'cancel'] as const)('reuses the key after a lost %s response', async (action) => {
    const requests: InternalAxiosRequestConfig[] = []
    api.defaults.adapter = async (config) => {
      requests.push(config)
      if (requests.length === 1) throw new AxiosError('Network Error', 'ERR_NETWORK', config)
      return response(config)
    }
    const { result } = renderHook(
      () => {
        const create = useCreateDocumentMutation('purchase-inbound')
        const change = useDocumentActionMutation('purchase-inbound', action === 'create' ? 'submit' : action)
        return { create, change }
      },
      { wrapper },
    )
    await act(async () => {
      const doc =
        action === 'create' ? await result.current.create.mutateAsync(payload) : await result.current.change.mutateAsync('original')
      expect(doc.id).toBe('original')
    })
    expect(requests).toHaveLength(2)
    expect(requests[0]?.headers.get('Idempotency-Key')).toBeTruthy()
    expect(requests[1]?.headers.get('Idempotency-Key')).toBe(requests[0]?.headers.get('Idempotency-Key'))
    expect(requests[1]?.data).toBe(requests[0]?.data)
  })

  it('surfaces repeated failures and preserves the create key for a manual retry, then starts a new intent after success', async () => {
    const keys: unknown[] = []
    let failing = true
    api.defaults.adapter = async (config) => {
      keys.push(config.headers.get('Idempotency-Key'))
      if (failing) throw new AxiosError('Network Error', 'ERR_NETWORK', config)
      return response(config)
    }
    const { result } = renderHook(() => useCreateDocumentMutation('purchase-inbound'), { wrapper })
    await act(async () => {
      await expect(result.current.mutateAsync(payload)).rejects.toMatchObject({ code: 'ERR_NETWORK' })
    })
    expect(keys).toHaveLength(2)
    failing = false
    await act(async () => {
      await result.current.mutateAsync({ ...payload })
    })
    expect(new Set(keys).size).toBe(1)
    await act(async () => {
      await result.current.mutateAsync(payload)
    })
    expect(keys[3]).not.toBe(keys[0])
  })

  it.each(['submit', 'approve', 'cancel'] as const)('keeps the %s key for a manual retry after two lost responses', async (action) => {
    const keys: unknown[] = []
    let failing = true
    api.defaults.adapter = async (config) => {
      keys.push(config.headers.get('Idempotency-Key'))
      if (failing) throw new AxiosError('timeout', 'ECONNABORTED', config)
      return response(config)
    }
    const { result } = renderHook(() => useDocumentActionMutation('purchase-inbound', action), { wrapper })
    await act(async () => {
      await expect(result.current.mutateAsync('original')).rejects.toMatchObject({ code: 'ECONNABORTED' })
    })
    expect(keys).toHaveLength(2)
    failing = false
    await act(async () => {
      await result.current.mutateAsync('original')
    })
    expect(new Set(keys).size).toBe(1)
  })

  it('uses a new intent when the user changes the payload after failure', async () => {
    const keys: unknown[] = []
    api.defaults.adapter = async (config) => {
      keys.push(config.headers.get('Idempotency-Key'))
      throw new AxiosError('Network Error', 'ERR_NETWORK', config)
    }
    const { result } = renderHook(() => useCreateDocumentMutation('purchase-inbound'), { wrapper })
    await act(async () => {
      await expect(result.current.mutateAsync(payload)).rejects.toMatchObject({ code: 'ERR_NETWORK' })
    })
    await act(async () => {
      await expect(result.current.mutateAsync({ ...payload, remark: 'new intent' })).rejects.toMatchObject({ code: 'ERR_NETWORK' })
    })
    expect(keys).toHaveLength(4)
    expect(keys[2]).not.toBe(keys[0])
  })

  it.each([
    ['HTTP conflict', '/purchase-inbounds', 'ERR_BAD_REQUEST', 409],
    ['HTTP server error', '/purchase-inbounds', 'ERR_BAD_RESPONSE', 500],
    ['cancellation', '/purchase-inbounds', 'ERR_CANCELED', undefined],
    ['other document', '/sales-outbounds/x/approve', 'ERR_NETWORK', undefined],
    ['read request', '/purchase-inbounds', 'ERR_NETWORK', undefined],
  ] as const)('does not replay %s', async (_name, url, code, status) => {
    let count = 0
    api.defaults.adapter = (async (config) => {
      count++
      throw new AxiosError('failure', code, config, undefined, status ? { ...response(config), status } : undefined)
    }) satisfies AxiosAdapter
    await expect(api.request({ method: _name === 'read request' ? 'get' : 'post', url })).rejects.toMatchObject({ code })
    expect(count).toBe(1)
  })
})
