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
  type PartyRecord,
  type ProductRecord,
  type WarehouseRecord,
} from '../../api'
import { emptyPartyForm, emptyProductForm, moneyToCents } from '../helpers'
import type { MasterTabKey, PartyForm, ProductForm } from '../types'

type UseMasterDataWorkspaceOptions = {
  setPageBusy: (value: boolean) => void
  setPageError: (value: string) => void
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
      } else {
        await createProduct(payload)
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
        } else {
          await createSupplier(payload)
        }
        setSupplierForm(emptyPartyForm())
      } else {
        if (current.id) {
          await updateCustomer(current.id, payload)
        } else {
          await createCustomer(payload)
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

  async function importProductsFile(file: File) {
    options.setPageBusy(true)
    try {
      await importProducts(file)
      await loadMasterDataView()
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法导入商品'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function importPartyFile(kind: 'supplier' | 'customer', file: File) {
    options.setPageBusy(true)
    try {
      if (kind === 'supplier') {
        await importSuppliers(file)
      } else {
        await importCustomers(file)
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
    loadMasterDataView,
    editProduct,
    editParty,
    saveProduct,
    saveParty,
    importProductsFile,
    importPartyFile,
  }
}
