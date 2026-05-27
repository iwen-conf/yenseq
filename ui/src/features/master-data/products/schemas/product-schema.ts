import { z } from 'zod'

const TAX_MODE = ['EXCLUSIVE', 'INCLUSIVE'] as const

export const productFormSchema = z.object({
  name: z.string().trim().min(1, '请填写商品名称').max(120, '商品名称过长'),
  sku_code: z.string().trim().max(64, 'SKU 编码过长').optional().default(''),
  barcode: z.string().trim().max(64, '条码过长').optional().default(''),
  category_name: z.string().trim().max(64, '分类名过长').optional().default(''),
  unit_name: z.string().trim().max(16, '单位名过长').optional().default(''),
  default_purchase_price_cents: z
    .number({ message: '请填写默认进价' })
    .int()
    .min(0, '默认进价不能为负'),
  default_sale_price_cents: z
    .number({ message: '请填写默认售价' })
    .int()
    .min(0, '默认售价不能为负'),
  /** 0 ~ 10000 (0% ~ 100%) */
  default_tax_rate_bps: z.number().int().min(0, '税率不能为负').max(10000, '税率最大 100%'),
  tax_mode: z.enum(TAX_MODE).default('EXCLUSIVE'),
  low_stock_threshold: z.number().int().min(0, '阈值不能为负').default(0),
  status: z.enum(['active', 'inactive']).default('active'),
})

export type ProductFormValues = z.infer<typeof productFormSchema>

export const PRODUCT_FORM_DEFAULTS: ProductFormValues = {
  name: '',
  sku_code: '',
  barcode: '',
  category_name: '',
  unit_name: '',
  default_purchase_price_cents: 0,
  default_sale_price_cents: 0,
  default_tax_rate_bps: 0,
  tax_mode: 'EXCLUSIVE',
  low_stock_threshold: 0,
  status: 'active',
}
