import type {
  AdminConsolePermissionMatrix,
  PermissionProfile,
  UserRole,
} from '@/types/api'

/** 后端角色 key 与 matrix 字段的映射。 */
const ROLE_MATRIX_KEY: Record<UserRole, keyof AdminConsolePermissionMatrix> = {
  owner: 'owner',
  admin: 'admin',
  buyer: 'buyer',
  seller: 'seller',
  warehouse_clerk: 'warehouse_clerk',
  auditor: 'auditor',
}

export function profileForRole(
  matrix: AdminConsolePermissionMatrix | null | undefined,
  role: string | undefined,
): PermissionProfile | null {
  if (!matrix || !role) return null
  const key = ROLE_MATRIX_KEY[role as UserRole]
  if (!key) return null
  return matrix[key] ?? null
}
