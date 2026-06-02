import { useState } from 'react'
import { PackageCheckIcon, TruckIcon, CheckSquareIcon } from 'lucide-react'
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
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAllocateShipment, useShipShipment, useReceiveShipment } from '@/lib/queries/supply-chain'
import { getErrorMessage } from '@/lib/api/envelope'
import type { Shipment } from '@/lib/api/resources/supply-chain'
import { useAuthStore } from '@/lib/stores/auth-store'
import { canAllocateShipment, canShipShipment, canReceiveShipment } from './gating'

export interface ShipmentActionsProps {
  shipment: Shipment | null
}

export function ShipmentActions({ shipment }: ShipmentActionsProps) {
  const me = useAuthStore((s) => s.me)
  
  const [allocateOpen, setAllocateOpen] = useState(false)
  const [shipOpen, setShipOpen] = useState(false)
  const [receiveOpen, setReceiveOpen] = useState(false)

  const [formData, setFormData] = useState({ carrier: '', tracking_no: '', remark: '' })

  const allocateMutation = useAllocateShipment()
  const shipMutation = useShipShipment()
  const receiveMutation = useReceiveShipment()

  if (!shipment) return null

  const isAllocating = shipment.status === 'allocating'
  const isShipped = shipment.status === 'shipped'

  const showAllocate = isAllocating && canAllocateShipment(me)
  const showShip = isAllocating && canShipShipment(me)
  const showReceive = isShipped && canReceiveShipment(me)

  if (!showAllocate && !showShip && !showReceive) return null

  const handleAllocate = () => {
    allocateMutation.mutate({ id: shipment.id, params: formData }, {
      onSuccess: () => {
        toast.success('配货成功')
        setAllocateOpen(false)
      },
      onError: (err) => toast.error(getErrorMessage(err, '配货失败')),
    })
  }

  const handleShip = () => {
    shipMutation.mutate({ id: shipment.id, params: formData }, {
      onSuccess: () => {
        toast.success('发货成功')
        setShipOpen(false)
      },
      onError: (err) => toast.error(getErrorMessage(err, '发货失败')),
    })
  }

  const handleReceive = () => {
    receiveMutation.mutate(shipment.id, {
      onSuccess: () => {
        toast.success('收货成功')
        setReceiveOpen(false)
      },
      onError: (err) => toast.error(getErrorMessage(err, '收货失败')),
    })
  }

  return (
    <div className="flex gap-2">
      {/* Allocate Dialog */}
      {showAllocate && (
        <Dialog open={allocateOpen} onOpenChange={setAllocateOpen}>
          <Button variant="outline" onClick={() => {
            setFormData({ carrier: '', tracking_no: '', remark: '' })
            setAllocateOpen(true)
          }}>
            <PackageCheckIcon className="mr-2 size-4" />
            配货确认
          </Button>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>确认配货</DialogTitle>
              <DialogDescription>
                确认已完成商品拣选与打包。如果无需记录物流信息，可直接发货。
              </DialogDescription>
            </DialogHeader>
            <DialogFooter>
              <Button variant="outline" onClick={() => setAllocateOpen(false)}>取消</Button>
              <Button onClick={handleAllocate} disabled={allocateMutation.isPending}>确认配货</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      )}

      {/* Ship Dialog */}
      {showShip && (
        <Dialog open={shipOpen} onOpenChange={setShipOpen}>
          <Button onClick={() => {
            setFormData({ carrier: '', tracking_no: '', remark: '' })
            setShipOpen(true)
          }}>
            <TruckIcon className="mr-2 size-4" />
            立即发货
          </Button>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>确认发货</DialogTitle>
              <DialogDescription>
                发货后库存将会发生对应单据类型的出库扣减，且无法撤销。
              </DialogDescription>
            </DialogHeader>
            <div className="grid gap-4 py-4">
              <div className="space-y-2">
                <Label>承运商 (选填)</Label>
                <Input value={formData.carrier} onChange={e => setFormData(s => ({ ...s, carrier: e.target.value }))} placeholder="例如: 顺丰速运" />
              </div>
              <div className="space-y-2">
                <Label>物流单号 (选填)</Label>
                <Input value={formData.tracking_no} onChange={e => setFormData(s => ({ ...s, tracking_no: e.target.value }))} placeholder="输入单号" />
              </div>
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => setShipOpen(false)}>取消</Button>
              <Button onClick={handleShip} disabled={shipMutation.isPending}>确认发货</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      )}

      {/* Receive Dialog */}
      {showReceive && (
        <Dialog open={receiveOpen} onOpenChange={setReceiveOpen}>
          <Button onClick={() => setReceiveOpen(true)}>
            <CheckSquareIcon className="mr-2 size-4" />
            确认收货
          </Button>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>确认收货</DialogTitle>
              <DialogDescription>
                请确认您已清点实物数量无误。收货后库存将会入库，且单据变更为已完成状态。
              </DialogDescription>
            </DialogHeader>
            <DialogFooter>
              <Button variant="outline" onClick={() => setReceiveOpen(false)}>取消</Button>
              <Button onClick={handleReceive} disabled={receiveMutation.isPending}>确认收货</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      )}
    </div>
  )
}
