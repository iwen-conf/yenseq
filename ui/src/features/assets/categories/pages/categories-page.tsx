import React, { useEffect, useState } from 'react'
import { toast } from 'sonner'
import { PlusIcon, EditIcon, TrashIcon, LinkIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/layout/page-header'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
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
import { assetsApi, type AssetCategory } from '@/lib/api/resources/assets'
import { CategoryTreePicker } from '../../components/CategoryTreePicker'

export function AssetCategoriesPage() {
  const [categories, setCategories] = useState<AssetCategory[]>([])
  const [loading, setLoading] = useState(false)
  
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingCat, setEditingCat] = useState<AssetCategory | null>(null)
  const [formData, setFormData] = useState({ code: '', name: '' })

  const [reparentOpen, setReparentOpen] = useState(false)
  const [reparentTargetId, setReparentTargetId] = useState<string | null>(null)
  const [newParentId, setNewParentId] = useState<string>('')

  const loadData = () => {
    setLoading(true)
    assetsApi.listCategories()
      .then(res => setCategories(res.items || []))
      .catch(console.error)
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    loadData()
  }, [])

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!formData.code || !formData.name) {
      toast.error('请填写编码和名称')
      return
    }

    try {
      if (editingCat) {
        await assetsApi.updateCategory(editingCat.id, formData)
        toast.success('更新类目成功')
      } else {
        await assetsApi.createCategory({ ...formData, parent_id: null })
        toast.success('新建类目成功')
      }
      setDialogOpen(false)
      loadData()
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      toast.error(err.response?.data?.error || '操作失败')
    }
  }

  const handleReparent = async () => {
    if (!reparentTargetId) return
    try {
      await assetsApi.reparentCategory(reparentTargetId, { parent_id: newParentId || null })
      toast.success('类目层级已更新')
      setReparentOpen(false)
      loadData()
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      toast.error(err.response?.data?.error || '操作失败')
    }
  }

  const handleInactivate = async (id: string) => {
    if (!window.confirm('确认停用此分类？')) return
    try {
      await assetsApi.inactivateCategory(id)
      toast.success('已停用')
      loadData()
    } // eslint-disable-next-line @typescript-eslint/no-explicit-any
    catch (err: any) {
      toast.error(err.response?.data?.error || '操作失败')
    }
  }

  const openNew = () => {
    setEditingCat(null)
    setFormData({ code: '', name: '' })
    setDialogOpen(true)
  }

  const openEdit = (cat: AssetCategory) => {
    setEditingCat(cat)
    setFormData({ code: cat.code, name: cat.name })
    setDialogOpen(true)
  }

  const openReparent = (cat: AssetCategory) => {
    setReparentTargetId(cat.id)
    setNewParentId(cat.parent_id || '')
    setReparentOpen(true)
  }

  const sortedCats = [...categories].sort((a, b) => a.path.localeCompare(b.path))

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader title="资产类目" description="管理固定资产类目树">
        <Button onClick={openNew}>
          <PlusIcon className="mr-2 h-4 w-4" /> 新建顶级类目
        </Button>
      </PageHeader>

      <div className="rounded-md border bg-card">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>类目名称</TableHead>
              <TableHead>编码</TableHead>
              <TableHead>层级路径</TableHead>
              <TableHead>状态</TableHead>
              <TableHead className="text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {loading ? (
              <TableRow><TableCell colSpan={5} className="h-24 text-center">加载中...</TableCell></TableRow>
            ) : sortedCats.length === 0 ? (
              <TableRow><TableCell colSpan={5} className="h-24 text-center">暂无类目记录</TableCell></TableRow>
            ) : (
              sortedCats.map(cat => (
                <TableRow key={cat.id}>
                  <TableCell>
                    <span style={{ marginLeft: `${cat.depth * 20}px` }}>{cat.name}</span>
                  </TableCell>
                  <TableCell>{cat.code}</TableCell>
                  <TableCell className="text-muted-foreground">{cat.path}</TableCell>
                  <TableCell>
                    <span className={`px-2 py-1 text-xs rounded-full ${cat.status === 'active' ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-700'}`}>
                      {cat.status === 'active' ? '生效中' : '已停用'}
                    </span>
                  </TableCell>
                  <TableCell className="text-right">
                    <div className="flex justify-end gap-2">
                      <Button variant="ghost" size="icon" onClick={() => openEdit(cat)} title="编辑基本信息">
                        <EditIcon className="h-4 w-4" />
                      </Button>
                      <Button variant="ghost" size="icon" onClick={() => openReparent(cat)} title="变更父节点">
                        <LinkIcon className="h-4 w-4" />
                      </Button>
                      <Button variant="ghost" size="icon" className="text-destructive hover:text-destructive hover:bg-destructive/10" onClick={() => handleInactivate(cat.id)} title="停用">
                        <TrashIcon className="h-4 w-4" />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {/* Edit Dialog */}
      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{editingCat ? '编辑类目' : '新建类目'}</DialogTitle>
            <DialogDescription>
              配置分类基本信息，变更层级关系请使用"变更父节点"功能。
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleSave} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="code">分类编码 <span className="text-red-500">*</span></Label>
              <Input id="code" required value={formData.code} onChange={e => setFormData(s => ({ ...s, code: e.target.value }))} disabled={!!editingCat} />
              {!!editingCat && <p className="text-xs text-muted-foreground">编码一旦创建无法修改。</p>}
            </div>
            <div className="space-y-2">
              <Label htmlFor="name">分类名称 <span className="text-red-500">*</span></Label>
              <Input id="name" required value={formData.name} onChange={e => setFormData(s => ({ ...s, name: e.target.value }))} />
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setDialogOpen(false)}>取消</Button>
              <Button type="submit">保存</Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Reparent Dialog */}
      <Dialog open={reparentOpen} onOpenChange={setReparentOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>变更父节点</DialogTitle>
            <DialogDescription>
              选择一个新的父级类目，将当前类目及其所有子节点移动至新层级下。
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label>目标父节点</Label>
              <CategoryTreePicker 
                value={newParentId} 
                onChange={setNewParentId} 
                placeholder="留空则设为顶级类目" 
              />
            </div>
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setReparentOpen(false)}>取消</Button>
            <Button onClick={handleReparent}>确认变更</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
