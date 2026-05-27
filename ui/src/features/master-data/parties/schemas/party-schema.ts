import { z } from 'zod'

export const partyFormSchema = z.object({
  name: z.string().trim().min(1, '请填写名称').max(120, '名称过长'),
  contact_name: z.string().trim().max(64, '联系人过长').optional().default(''),
  phone: z.string().trim().max(32, '电话过长').optional().default(''),
  email: z
    .string()
    .trim()
    .max(120, '邮箱过长')
    .optional()
    .default('')
    .refine((value) => !value || /.+@.+\..+/.test(value), '邮箱格式不正确'),
  address: z.string().trim().max(255, '地址过长').optional().default(''),
  tax_no: z.string().trim().max(64, '税号过长').optional().default(''),
  payment_term_days: z.number().int().min(0, '账期不能为负').max(365, '账期不能超过 365 天').default(0),
  status: z.enum(['active', 'inactive']).default('active'),
})

export type PartyFormValues = z.infer<typeof partyFormSchema>

export const PARTY_FORM_DEFAULTS: PartyFormValues = {
  name: '',
  contact_name: '',
  phone: '',
  email: '',
  address: '',
  tax_no: '',
  payment_term_days: 0,
  status: 'active',
}

export type PartyKind = 'supplier' | 'customer'

export const PARTY_COPY: Record<PartyKind, { entity: string; create: string; edit: string; nameLabel: string }> = {
  supplier: { entity: '供应商', create: '新建供应商', edit: '编辑供应商', nameLabel: '供应商名称' },
  customer: { entity: '客户', create: '新建客户', edit: '编辑客户', nameLabel: '客户名称' },
}
