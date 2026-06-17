import { zhCN, type TextTree } from './zh-CN'

type Path<T, Prefix extends string = ''> = {
  [K in keyof T & string]: T[K] extends string
    ? `${Prefix}${K}`
    : T[K] extends Record<string, unknown>
      ? Path<T[K], `${Prefix}${K}.`>
      : never
}[keyof T & string]

export type TextKey = Path<TextTree>

/** 非 React 环境调用。 */
export function text(key: TextKey, fallback = ''): string {
  const parts = key.split('.')
  let cursor: unknown = zhCN
  for (const part of parts) {
    if (cursor && typeof cursor === 'object' && part in (cursor as Record<string, unknown>)) {
      cursor = (cursor as Record<string, unknown>)[part]
    } else {
      return fallback || key
    }
  }
  return typeof cursor === 'string' ? cursor : fallback || key
}

/** React hook；如需接入 i18next 等库，只需修改此处实现。 */
export function useText() {
  return text
}
