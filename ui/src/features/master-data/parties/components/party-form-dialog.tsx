import { zodResolver } from '@hookform/resolvers/zod'
import { AlertCircleIcon, Loader2Icon } from 'lucide-react'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { getErrorMessage } from '@/lib/api/envelope'
import {
  useCustomerSaveMutation,
  useSupplierSaveMutation,
} from '@/lib/queries/master-data'
import type { Customer, Supplier } from '@/types/api'

import {
  PARTY_COPY,
  PARTY_FORM_DEFAULTS,
  partyFormSchema,
  type PartyFormValues,
  type PartyKind,
} from '../schemas/party-schema'

type Party = Supplier | Customer

function partyToValues(party: Party): PartyFormValues {
  return {
    name: party.name,
    contact_name: party.contact_name ?? '',
    phone: party.phone ?? '',
    email: party.email ?? '',
    address: party.address ?? '',
    tax_no: party.tax_no ?? '',
    payment_term_days: party.payment_term_days ?? 0,
    status: party.status === 'inactive' ? 'inactive' : 'active',
  }
}

interface PartyFormDialogProps {
  kind: PartyKind
  open: boolean
  onOpenChange: (open: boolean) => void
  party?: Party | null
  onSaved?: (party: Party) => void
}

export function PartyFormDialog({ kind, open, onOpenChange, party, onSaved }: PartyFormDialogProps) {
  const copy = PARTY_COPY[kind]
  const isEdit = Boolean(party)
  const form = useForm<PartyFormValues>({
    resolver: zodResolver(partyFormSchema),
    defaultValues: party ? partyToValues(party) : PARTY_FORM_DEFAULTS,
  })

  const supplierSave = useSupplierSaveMutation()
  const customerSave = useCustomerSaveMutation()
  const save = kind === 'supplier' ? supplierSave : customerSave
  const { reset: resetForm } = form
  const { reset: resetSaveState } = save

  useEffect(() => {
    if (!open) return
    resetForm(party ? partyToValues(party) : PARTY_FORM_DEFAULTS)
    resetSaveState()
  }, [open, party, resetForm, resetSaveState])

  const onSubmit = form.handleSubmit(async (values) => {
    try {
      const payload = {
        ...values,
        contact_name: values.contact_name ?? '',
        phone: values.phone ?? '',
        email: values.email ?? '',
        address: values.address ?? '',
        tax_no: values.tax_no ?? '',
      }
      const saved = (await save.mutateAsync(
        party?.id ? { id: party.id, payload } : { payload },
      )) as Party
      toast.success(isEdit ? `${copy.entity}已更新` : `${copy.entity}已创建`)
      onSaved?.(saved)
      onOpenChange(false)
    } catch {
      /* banner */
    }
  })

  const serverError =
    save.isError && !save.isPending ? getErrorMessage(save.error, '保存失败，请稍后重试') : null

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-xl">
        <DialogHeader>
          <DialogTitle>{isEdit ? copy.edit : copy.create}</DialogTitle>
          <DialogDescription>
            名称必填且唯一；账期单位为天（0 表示款到货齐）。
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form noValidate onSubmit={onSubmit} className="space-y-4">
            {serverError ? (
              <div
                role="alert"
                className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/5 px-3 py-2 text-sm text-destructive"
              >
                <AlertCircleIcon className="mt-0.5 size-4" aria-hidden="true" />
                <span>{serverError}</span>
              </div>
            ) : null}

            <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem className="md:col-span-2">
                    <FormLabel>{copy.nameLabel}</FormLabel>
                    <FormControl>
                      <Input autoFocus placeholder="必填，唯一" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="contact_name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>联系人</FormLabel>
                    <FormControl>
                      <Input placeholder="可选" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="phone"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>电话</FormLabel>
                    <FormControl>
                      <Input placeholder="可选" inputMode="tel" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="email"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>邮箱</FormLabel>
                    <FormControl>
                      <Input placeholder="可选" inputMode="email" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="tax_no"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>税号</FormLabel>
                    <FormControl>
                      <Input placeholder="可选" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="address"
                render={({ field }) => (
                  <FormItem className="md:col-span-2">
                    <FormLabel>地址</FormLabel>
                    <FormControl>
                      <Textarea rows={2} placeholder="可选" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="payment_term_days"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>账期（天）</FormLabel>
                    <FormControl>
                      <Input
                        inputMode="numeric"
                        value={String(field.value ?? 0)}
                        onChange={(event) => {
                          const raw = event.target.value.trim()
                          if (raw === '') {
                            field.onChange(0)
                            return
                          }
                          const num = Number(raw)
                          if (!Number.isFinite(num)) return
                          field.onChange(Math.max(0, Math.min(365, Math.round(num))))
                        }}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="status"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>状态</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="active">启用</SelectItem>
                        <SelectItem value="inactive">停用</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <DialogFooter className="gap-2">
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                取消
              </Button>
              <Button type="submit" disabled={save.isPending}>
                {save.isPending ? (
                  <span className="inline-flex items-center gap-1">
                    <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
                    保存中
                  </span>
                ) : isEdit ? (
                  '保存'
                ) : (
                  '创建'
                )}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
