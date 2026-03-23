import { render, waitFor } from '@solidjs/testing-library'
import { vi, describe, it, expect, beforeEach } from 'vitest'

const masterDataApiMocks = vi.hoisted(() => ({
  createCustomer: vi.fn(),
  createProduct: vi.fn(),
  createSupplier: vi.fn(),
  getErrorMessage: vi.fn(),
  importCustomers: vi.fn(),
  importProducts: vi.fn(),
  importSuppliers: vi.fn(),
  listCustomers: vi.fn(),
  listProducts: vi.fn(),
  listSuppliers: vi.fn(),
  listWarehouses: vi.fn(),
  updateCustomer: vi.fn(),
  updateProduct: vi.fn(),
  updateSupplier: vi.fn(),
}))

vi.mock('../../api', () => ({
  createCustomer: masterDataApiMocks.createCustomer,
  createProduct: masterDataApiMocks.createProduct,
  createSupplier: masterDataApiMocks.createSupplier,
  getErrorMessage: masterDataApiMocks.getErrorMessage,
  importCustomers: masterDataApiMocks.importCustomers,
  importProducts: masterDataApiMocks.importProducts,
  importSuppliers: masterDataApiMocks.importSuppliers,
  listCustomers: masterDataApiMocks.listCustomers,
  listProducts: masterDataApiMocks.listProducts,
  listSuppliers: masterDataApiMocks.listSuppliers,
  listWarehouses: masterDataApiMocks.listWarehouses,
  updateCustomer: masterDataApiMocks.updateCustomer,
  updateProduct: masterDataApiMocks.updateProduct,
  updateSupplier: masterDataApiMocks.updateSupplier,
}))

import { useMasterDataWorkspace } from './useMasterDataWorkspace'

describe('useMasterDataWorkspace', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    masterDataApiMocks.getErrorMessage.mockImplementation((error: unknown, fallback = '请求失败') =>
      error instanceof Error ? error.message : fallback,
    )
  })

  it('loads master data lists', async () => {
    masterDataApiMocks.listWarehouses.mockResolvedValue([{ id: 'wh-1', name: '默认仓' }])
    masterDataApiMocks.listProducts.mockResolvedValue([{ id: 'p-1', name: '可乐' }])
    masterDataApiMocks.listSuppliers.mockResolvedValue([{ id: 's-1', name: '杭州供应商' }])
    masterDataApiMocks.listCustomers.mockResolvedValue([{ id: 'c-1', name: '零售客户' }])

    let workspace!: ReturnType<typeof useMasterDataWorkspace>
    render(() => {
      workspace = useMasterDataWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        setPageNotice: vi.fn(),
      })
      return null
    })

    await workspace.loadMasterDataView()

    expect(workspace.warehouses()).toEqual([{ id: 'wh-1', name: '默认仓' }])
    expect(workspace.products()).toEqual([{ id: 'p-1', name: '可乐' }])
    expect(workspace.suppliers()).toEqual([{ id: 's-1', name: '杭州供应商' }])
    expect(workspace.customers()).toEqual([{ id: 'c-1', name: '零售客户' }])
  })

  it('creates product and resets form', async () => {
    masterDataApiMocks.createProduct.mockResolvedValue({})
    masterDataApiMocks.listWarehouses.mockResolvedValue([])
    masterDataApiMocks.listProducts.mockResolvedValue([])
    masterDataApiMocks.listSuppliers.mockResolvedValue([])
    masterDataApiMocks.listCustomers.mockResolvedValue([])

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    let workspace!: ReturnType<typeof useMasterDataWorkspace>
    render(() => {
      workspace = useMasterDataWorkspace({
        setPageBusy,
        setPageError,
        setPageNotice: vi.fn(),
      })
      return null
    })

    workspace.setProductForm({
      id: '',
      name: '燕麦奶',
      sku_code: 'OAT-001',
      barcode: '',
      category_name: '饮料',
      unit_name: '瓶',
      default_purchase_price: '5.2',
      default_sale_price: '8.8',
      default_tax_rate: '13',
      low_stock_threshold: '6',
      status: 'active',
    })
    await workspace.saveProduct()

    expect(masterDataApiMocks.createProduct).toHaveBeenCalledWith({
      name: '燕麦奶',
      sku_code: 'OAT-001',
      barcode: '',
      category_name: '饮料',
      unit_name: '瓶',
      default_purchase_price_cents: 520,
      default_sale_price_cents: 880,
      default_tax_rate_bps: 1300,
      low_stock_threshold: 6,
      tax_mode: 'EXCLUSIVE',
      status: 'active',
    })
    expect(workspace.productForm().name).toBe('')
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageError).not.toHaveBeenCalled()
  })

  it('edits and saves supplier', async () => {
    masterDataApiMocks.updateSupplier.mockResolvedValue({})
    masterDataApiMocks.listWarehouses.mockResolvedValue([])
    masterDataApiMocks.listProducts.mockResolvedValue([])
    masterDataApiMocks.listSuppliers.mockResolvedValue([])
    masterDataApiMocks.listCustomers.mockResolvedValue([])

    let workspace!: ReturnType<typeof useMasterDataWorkspace>
    render(() => {
      workspace = useMasterDataWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        setPageNotice: vi.fn(),
      })
      return null
    })

    workspace.editParty('supplier', {
      id: 's-1',
      name: '杭州供应商',
      contact_name: '老王',
      phone: '123456',
      email: '',
      address: '杭州',
      tax_no: 'TAX123',
      payment_term_days: 30,
      status: 'active',
      created_at: '2026-03-23T00:00:00Z',
      updated_at: '2026-03-23T00:00:00Z',
    })
    await workspace.saveParty('supplier')

    expect(masterDataApiMocks.updateSupplier).toHaveBeenCalledWith('s-1', {
      name: '杭州供应商',
      contact_name: '老王',
      phone: '123456',
      email: '',
      address: '杭州',
      tax_no: 'TAX123',
      payment_term_days: 30,
      status: 'active',
    })
  })

  it('rejects empty customer name before save', async () => {
    const setPageError = vi.fn()
    let workspace!: ReturnType<typeof useMasterDataWorkspace>
    render(() => {
      workspace = useMasterDataWorkspace({
        setPageBusy: vi.fn(),
        setPageError,
        setPageNotice: vi.fn(),
      })
      return null
    })

    workspace.setCustomerForm({
      id: '',
      name: '',
      contact_name: '',
      phone: '',
      email: '',
      address: '',
      tax_no: '',
      payment_term_days: '0',
      status: 'active',
    })
    await workspace.saveParty('customer')

    await waitFor(() => {
      expect(setPageError).toHaveBeenCalledWith('请填写客户名称')
    })
    expect(masterDataApiMocks.createCustomer).not.toHaveBeenCalled()
  })

  it('imports product workbook and refreshes list', async () => {
    masterDataApiMocks.importProducts.mockResolvedValue({
      created_count: 1,
      updated_count: 1,
      failed_count: 1,
      skipped_count: 0,
      total_rows: 3,
      items: [
        { row_no: 2, action: 'CREATED', name: '导入燕麦奶', message: '新增成功' },
        { row_no: 3, action: 'UPDATED', name: '经典可乐', message: '按 SKU 更新' },
        { row_no: 4, action: 'FAILED', name: '坏数据', message: '默认采购价格式错误' },
      ],
    })
    masterDataApiMocks.listWarehouses.mockResolvedValue([])
    masterDataApiMocks.listProducts.mockResolvedValue([{ id: 'p-2', name: '导入燕麦奶' }])
    masterDataApiMocks.listSuppliers.mockResolvedValue([])
    masterDataApiMocks.listCustomers.mockResolvedValue([])

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    const setPageNotice = vi.fn()
    let workspace!: ReturnType<typeof useMasterDataWorkspace>
    render(() => {
      workspace = useMasterDataWorkspace({
        setPageBusy,
        setPageError,
        setPageNotice,
      })
      return null
    })

    const file = new File(['name,sku_code\n导入燕麦奶,OAT-001\n'], 'products.csv', { type: 'text/csv' })
    await workspace.importProductsFile(file)

    expect(masterDataApiMocks.importProducts).toHaveBeenCalledWith(file)
    expect(workspace.products()).toEqual([{ id: 'p-2', name: '导入燕麦奶' }])
    expect(workspace.latestImportReport()?.kind).toBe('products')
    expect(workspace.latestImportReport()?.mode).toBe('initial')
    expect(workspace.latestImportReport()?.summary.failed_count).toBe(1)
    expect(workspace.latestImportReport()?.summary.items).toHaveLength(3)
    expect(setPageNotice).toHaveBeenCalledWith('商品导入完成：新增 1 条，更新 1 条，失败 1 条')
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageError).not.toHaveBeenCalled()
  })

  it('imports supplier workbook and refreshes list', async () => {
    masterDataApiMocks.importSuppliers.mockResolvedValue({
      created_count: 1,
      updated_count: 0,
      failed_count: 0,
      skipped_count: 0,
      total_rows: 1,
      items: [{ row_no: 2, action: 'CREATED', name: '导入供应商', message: '新增成功' }],
    })
    masterDataApiMocks.listWarehouses.mockResolvedValue([])
    masterDataApiMocks.listProducts.mockResolvedValue([])
    masterDataApiMocks.listSuppliers.mockResolvedValue([{ id: 's-2', name: '导入供应商' }])
    masterDataApiMocks.listCustomers.mockResolvedValue([])

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    let workspace!: ReturnType<typeof useMasterDataWorkspace>
    render(() => {
      workspace = useMasterDataWorkspace({
        setPageBusy,
        setPageError,
        setPageNotice: vi.fn(),
      })
      return null
    })

    const file = new File(['name,contact_name\n导入供应商,老王\n'], 'suppliers.csv', { type: 'text/csv' })
    await workspace.importPartyFile('supplier', file)

    expect(masterDataApiMocks.importSuppliers).toHaveBeenCalledWith(file)
    expect(workspace.suppliers()).toEqual([{ id: 's-2', name: '导入供应商' }])
    expect(workspace.latestImportReport()?.kind).toBe('suppliers')
    expect(workspace.latestImportReport()?.mode).toBe('initial')
    expect(workspace.latestImportReport()?.summary.items[0]?.message).toBe('新增成功')
    expect(setPageBusy).toHaveBeenCalledWith(true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(setPageError).not.toHaveBeenCalled()
  })

  it('detects repair import and reports repair round', async () => {
    masterDataApiMocks.importProducts
      .mockResolvedValueOnce({
        created_count: 1,
        updated_count: 0,
        failed_count: 1,
        skipped_count: 0,
        total_rows: 2,
        items: [
          { row_no: 2, action: 'CREATED', name: '导入燕麦奶', message: '新增成功' },
          { row_no: 3, action: 'FAILED', name: '坏数据', message: '默认采购价格式错误' },
        ],
      })
      .mockResolvedValueOnce({
        created_count: 0,
        updated_count: 1,
        failed_count: 0,
        skipped_count: 0,
        total_rows: 1,
        items: [{ row_no: 2, action: 'UPDATED', name: '坏数据', message: '按 SKU 更新' }],
      })
    masterDataApiMocks.listWarehouses.mockResolvedValue([])
    masterDataApiMocks.listProducts.mockResolvedValue([])
    masterDataApiMocks.listSuppliers.mockResolvedValue([])
    masterDataApiMocks.listCustomers.mockResolvedValue([])

    const setPageNotice = vi.fn()
    let workspace!: ReturnType<typeof useMasterDataWorkspace>
    render(() => {
      workspace = useMasterDataWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        setPageNotice,
      })
      return null
    })

    await workspace.importProductsFile(new File(['name,sku_code\n导入燕麦奶,OAT-001\n'], 'products.csv', { type: 'text/csv' }))
    const repairFile = new File(
      ['\uFEFF"# cloudpsi-repair-template","kind=products","generated_at=2026-03-23T00:00:00Z"\n"商品名称","SKU","错误说明"\n"坏数据","BAD-001","默认采购价格式错误"\n'],
      'fixed.csv',
      { type: 'text/csv' },
    )
    await workspace.importProductsFile(repairFile)

    expect(workspace.latestImportReport()?.mode).toBe('repair')
    expect(workspace.latestImportReport()?.repairRound).toBe(1)
    expect(workspace.latestImportReport()?.previousFailedCount).toBe(1)
    expect(setPageNotice).toHaveBeenLastCalledWith('商品修复导入完成：上一轮失败 1 条，本轮已全部处理')
  })

  it('downloads failed import rows from latest report', async () => {
    masterDataApiMocks.importProducts.mockResolvedValue({
      created_count: 1,
      updated_count: 0,
      failed_count: 1,
      skipped_count: 0,
      total_rows: 2,
      items: [
        { row_no: 2, action: 'CREATED', name: '导入燕麦奶', message: '新增成功' },
        { row_no: 3, action: 'FAILED', name: '坏数据', message: '默认采购价格式错误' },
      ],
    })
    masterDataApiMocks.listWarehouses.mockResolvedValue([])
    masterDataApiMocks.listProducts.mockResolvedValue([])
    masterDataApiMocks.listSuppliers.mockResolvedValue([])
    masterDataApiMocks.listCustomers.mockResolvedValue([])

    const createObjectURL = vi.fn(() => 'blob:report')
    const revokeObjectURL = vi.fn()
    const click = vi.fn()
    const append = vi.spyOn(document.body, 'append')
    const remove = vi.fn()
    const originalCreateElement = document.createElement.bind(document)
    vi.spyOn(document, 'createElement').mockImplementation((tagName: string) => {
      const element = originalCreateElement(tagName)
      if (tagName === 'a') {
        Object.defineProperty(element, 'click', { value: click })
        Object.defineProperty(element, 'remove', { value: remove })
      }
      return element
    })
    Object.defineProperty(window, 'URL', {
      configurable: true,
      value: { createObjectURL, revokeObjectURL },
    })

    let workspace!: ReturnType<typeof useMasterDataWorkspace>
    render(() => {
      workspace = useMasterDataWorkspace({
        setPageBusy: vi.fn(),
        setPageError: vi.fn(),
        setPageNotice: vi.fn(),
      })
      return null
    })

    await workspace.importProductsFile(new File(['content'], 'products.csv', { type: 'text/csv' }))
    workspace.downloadFailedImportRows()

    expect(createObjectURL).toHaveBeenCalledTimes(1)
    expect(click).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledTimes(1)
    append.mockRestore()
  })
})
