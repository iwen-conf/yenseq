import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'

import { DataTable, type DataTableColumn } from './data-table'

interface Row {
  id: string
  name: string
}

const sample: Row[] = Array.from({ length: 25 }, (_, index) => ({
  id: `id-${index + 1}`,
  name: `Row ${index + 1}`,
}))

const columns: DataTableColumn<Row>[] = [
  { id: 'name', header: '名称', cell: (row) => row.name },
  { id: 'id', header: 'ID', cell: (row) => row.id },
]

describe('DataTable', () => {
  it('renders rows', () => {
    render(<DataTable columns={columns} data={sample.slice(0, 3)} rowKey={(row) => row.id} />)
    expect(screen.getByText('Row 1')).toBeInTheDocument()
    expect(screen.getByText('Row 3')).toBeInTheDocument()
  })

  it('shows empty state when no rows', async () => {
    render(<DataTable columns={columns} data={[]} rowKey={(row) => row.id} />)
    expect(await screen.findByText(/暂无数据/)).toBeInTheDocument()
  })

  it('does not show empty state while loading', () => {
    render(<DataTable columns={columns} data={[]} loading rowKey={(row) => row.id} />)
    expect(screen.queryByText(/暂无数据/)).not.toBeInTheDocument()
  })

  it('paginates rows', async () => {
    render(<DataTable columns={columns} data={sample} rowKey={(row) => row.id} paginated pageSize={10} />)
    expect(screen.getByText('Row 1')).toBeInTheDocument()
    expect(screen.queryByText('Row 11')).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: '下一页' }))
    expect(screen.getByText('Row 11')).toBeInTheDocument()
    expect(screen.queryByText('Row 1')).not.toBeInTheDocument()
  })

  it('switches density', async () => {
    render(<DataTable columns={columns} data={sample.slice(0, 2)} rowKey={(row) => row.id} />)
    const compactButton = screen.getByRole('button', { name: '紧凑' })
    await userEvent.click(compactButton)
    expect(compactButton).toHaveAttribute('data-active', 'true')
  })
})
