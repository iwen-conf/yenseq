import { createSignal } from 'solid-js'

import {
  createCustomer,
  createProduct,
  createSupplier,
  getErrorMessage,
  importCustomers,
  importProducts,
  importSuppliers,
  listCustomers,
  listProducts,
  listSuppliers,
  listWarehouses,
  updateCustomer,
  updateProduct,
  updateSupplier,
  type ImportSummary,
  type PartyRecord,
  type ProductRecord,
  type WarehouseRecord,
} from '../../api'
import { buildFailedImportCsv, detectRepairImportFile, emptyPartyForm, emptyProductForm, moneyToCents } from '../helpers'
import type { ImportTriggerSource, LatestImportReport, MasterTabKey, PartyForm, ProductForm } from '../types'

type UseMasterDataWorkspaceOptions = {
  setPageBusy: (value: boolean) => void
  setPageError: (value: string) => void
  setPageNotice?: (value: string) => void
}

export function useMasterDataWorkspace(options: UseMasterDataWorkspaceOptions) {
  const [warehouses, setWarehouses] = createSignal<WarehouseRecord[]>([])
  const [products, setProducts] = createSignal<ProductRecord[]>([])
  const [suppliers, setSuppliers] = createSignal<PartyRecord[]>([])
  const [customers, setCustomers] = createSignal<PartyRecord[]>([])
  const [masterTab, setMasterTab] = createSignal<MasterTabKey>('products')
  const [productForm, setProductForm] = createSignal<ProductForm>(emptyProductForm())
  const [supplierForm, setSupplierForm] = createSignal<PartyForm>(emptyPartyForm())
  const [customerForm, setCustomerForm] = createSignal<PartyForm>(emptyPartyForm())
  const [latestImportReport, setLatestImportReport] = createSignal<LatestImportReport | null>(null)

  function downloadFailedImportRows() {
    const report = latestImportReport()
    if (!report) {
      options.setPageError('当前没有可导出的导入结果')
      return
    }
    const failedRows = report.summary.items.filter((item) => item.action === 'FAILED')
    if (failedRows.length === 0) {
      options.setPageError('最近一次导入没有失败行')
      return
    }

    const content = buildFailedImportCsv(report.kind, failedRows)
    const blob = new Blob([content], { type: 'text/csv;charset=utf-8' })
    const url = window.URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `cloudpsi-${report.kind}-import-failures.csv`
    document.body.append(anchor)
    anchor.click()
    anchor.remove()
    window.URL.revokeObjectURL(url)
    options.setPageNotice?.('失败行修复模板已下载')
  }

  async function loadMasterDataView() {
    const [nextWarehouses, nextProducts, nextSuppliers, nextCustomers] = await Promise.all([
      listWarehouses(),
      listProducts(),
      listSuppliers(),
      listCustomers(),
    ])
    setWarehouses(nextWarehouses)
    setProducts(nextProducts)
    setSuppliers(nextSuppliers)
    setCustomers(nextCustomers)
  }

  function editProduct(item: ProductRecord) {
    setProductForm({
      id: item.id,
      name: item.name,
      sku_code: item.sku_code || '',
      barcode: item.barcode || '',
      category_name: item.category_name || '',
      unit_name: item.unit_name || '',
      default_purchase_price: item.default_purchase_price_cents ? String(item.default_purchase_price_cents / 100) : '',
      default_sale_price: item.default_sale_price_cents ? String(item.default_sale_price_cents / 100) : '',
      default_tax_rate: String((item.default_tax_rate_bps || 0) / 100),
      low_stock_threshold: item.low_stock_threshold ? String(item.low_stock_threshold) : '',
      status: item.status || 'active',
    })
  }

  function editParty(kind: 'supplier' | 'customer', item: PartyRecord) {
    const next = {
      id: item.id,
      name: item.name,
      contact_name: item.contact_name || '',
      phone: item.phone || '',
      email: item.email || '',
      address: item.address || '',
      tax_no: item.tax_no || '',
      payment_term_days: String(item.payment_term_days || 0),
      status: item.status || 'active',
    }
    if (kind === 'supplier') {
      setSupplierForm(next)
      return
    }
    setCustomerForm(next)
  }

  async function saveProduct() {
    const current = productForm()
    if (!current.name.trim()) {
      options.setPageError('请填写商品名称')
      return
    }
    options.setPageBusy(true)
    try {
      const payload = {
        name: current.name.trim(),
        sku_code: current.sku_code.trim(),
        barcode: current.barcode.trim(),
        category_name: current.category_name.trim(),
        unit_name: current.unit_name.trim(),
        default_purchase_price_cents: moneyToCents(current.default_purchase_price),
        default_sale_price_cents: moneyToCents(current.default_sale_price),
        default_tax_rate_bps: Math.round((Number(current.default_tax_rate || '0') || 0) * 100),
        low_stock_threshold: Number(current.low_stock_threshold || '0') || 0,
        tax_mode: 'EXCLUSIVE',
        status: current.status || 'active',
      }
      if (current.id) {
        await updateProduct(current.id, payload)
        options.setPageNotice?.(`商品已更新：${current.name.trim()}`)
      } else {
        await createProduct(payload)
        options.setPageNotice?.(`商品已创建：${current.name.trim()}`)
      }
      setProductForm(emptyProductForm())
      await loadMasterDataView()
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法保存商品'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function saveParty(kind: 'supplier' | 'customer') {
    const current = kind === 'supplier' ? supplierForm() : customerForm()
    if (!current.name.trim()) {
      options.setPageError(kind === 'supplier' ? '请填写供应商名称' : '请填写客户名称')
      return
    }
    options.setPageBusy(true)
    try {
      const payload = {
        name: current.name.trim(),
        contact_name: current.contact_name.trim(),
        phone: current.phone.trim(),
        email: current.email.trim(),
        address: current.address.trim(),
        tax_no: current.tax_no.trim(),
        payment_term_days: Number(current.payment_term_days || '0') || 0,
        status: current.status || 'active',
      }
      if (kind === 'supplier') {
        if (current.id) {
          await updateSupplier(current.id, payload)
          options.setPageNotice?.(`供应商已更新：${current.name.trim()}`)
        } else {
          await createSupplier(payload)
          options.setPageNotice?.(`供应商已创建：${current.name.trim()}`)
        }
        setSupplierForm(emptyPartyForm())
      } else {
        if (current.id) {
          await updateCustomer(current.id, payload)
          options.setPageNotice?.(`客户已更新：${current.name.trim()}`)
        } else {
          await createCustomer(payload)
          options.setPageNotice?.(`客户已创建：${current.name.trim()}`)
        }
        setCustomerForm(emptyPartyForm())
      }
      await loadMasterDataView()
    } catch (error) {
      options.setPageError(getErrorMessage(error, kind === 'supplier' ? '暂时无法保存供应商' : '暂时无法保存客户'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function importProductsFile(file: File, source: ImportTriggerSource = 'standard') {
    options.setPageBusy(true)
    try {
      const summary = await importProducts(file)
      const report = await buildImportReport('products', file, summary, source)
      setLatestImportReport(report)
      options.setPageNotice?.(buildImportNotice('商品', report))
      await loadMasterDataView()
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法导入商品'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function importPartyFile(kind: 'supplier' | 'customer', file: File, source: ImportTriggerSource = 'standard') {
    options.setPageBusy(true)
    try {
      if (kind === 'supplier') {
        const summary = await importSuppliers(file)
        const report = await buildImportReport('suppliers', file, summary, source)
        setLatestImportReport(report)
        options.setPageNotice?.(buildImportNotice('供应商', report))
      } else {
        const summary = await importCustomers(file)
        const report = await buildImportReport('customers', file, summary, source)
        setLatestImportReport(report)
        options.setPageNotice?.(buildImportNotice('客户', report))
      }
      await loadMasterDataView()
    } catch (error) {
      options.setPageError(getErrorMessage(error, kind === 'supplier' ? '暂时无法导入供应商' : '暂时无法导入客户'))
    } finally {
      options.setPageBusy(false)
    }
  }

  return {
    warehouses,
    products,
    suppliers,
    customers,
    masterTab,
    setMasterTab,
    productForm,
    setProductForm,
    supplierForm,
    setSupplierForm,
    customerForm,
    setCustomerForm,
    latestImportReport,
    loadMasterDataView,
    editProduct,
    editParty,
    saveProduct,
    saveParty,
    importProductsFile,
    importPartyFile,
    downloadFailedImportRows,
  }

  async function buildImportReport(kind: MasterTabKey, file: File, summary: ImportSummary, source: ImportTriggerSource): Promise<LatestImportReport> {
    const previous = latestImportReport()
    const mode = source === 'repair-input' || await detectRepairImportFile(file, kind) ? 'repair' : 'initial'
    const previousFailedCount = previous?.kind === kind ? previous.summary.failed_count : 0
    const repairRound = mode === 'repair'
      ? previous?.kind === kind && previous.mode === 'repair'
        ? previous.repairRound + 1
        : 1
      : 0

    return {
      kind,
      summary,
      mode,
      sourceFileName: file.name,
      previousFailedCount,
      repairRound,
    }
  }
}

function buildImportNotice(label: string, report: LatestImportReport) {
  if (report.mode === 'repair') {
    if (report.summary.failed_count === 0 && report.previousFailedCount > 0) {
      return `${label}修复导入完成：上一轮失败 ${report.previousFailedCount} 条，本轮已全部处理`
    }
    return `${label}修复导入完成：新增 ${report.summary.created_count} 条，更新 ${report.summary.updated_count} 条，失败 ${report.summary.failed_count} 条`
  }
  return `${label}导入完成：新增 ${report.summary.created_count} 条，更新 ${report.summary.updated_count} 条，失败 ${report.summary.failed_count} 条`
}
