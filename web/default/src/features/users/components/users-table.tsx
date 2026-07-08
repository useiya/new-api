/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { useQuery } from '@tanstack/react-query'
import { getRouteApi } from '@tanstack/react-router'
import { useMediaQuery } from '@/hooks'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useTableUrlState } from '@/hooks/use-table-url-state'
import { cn } from '@/lib/utils'
import {
  DISABLED_ROW_DESKTOP,
  DISABLED_ROW_MOBILE,
  DataTablePage,
  useDataTable,
} from '@/components/data-table'
import { Button } from '@/components/ui/button'
import { getUsers, searchUsers } from '../api'
import {
  USER_STATUS,
  getUserStatusOptions,
  isUserDeleted,
} from '../constants'
import type { User } from '../types'
import { DataTableBulkActions } from './data-table-bulk-actions'
import { useUsersColumns } from './users-columns'
import { useUsers } from './users-provider'

const route = getRouteApi('/_authenticated/users/')
const USER_ID_SEARCH_PATTERN = /^\d+$/
const USER_STATUS_ALL_FILTER = 'all'
const DEFAULT_USER_STATUS_FILTER = String(USER_STATUS.ENABLED)

function isDisabledUserRow(user: User) {
  return isUserDeleted(user) || user.status === USER_STATUS.DISABLED
}

type UsersStatusQuickFilterProps = {
  selectedStatus: string
  onStatusChange: (value: string) => void
}

function StatusFilterPill(props: {
  active: boolean
  label: string
  onClick: () => void
}) {
  return (
    <Button
      type='button'
      variant='outline'
      size='sm'
      onClick={props.onClick}
      className={cn(
        'h-8 rounded-full border-border/80 bg-background px-3 text-sm font-semibold shadow-none transition-colors',
        'hover:border-primary/50 hover:bg-primary/5 hover:text-primary',
        props.active &&
          'border-primary/40 bg-primary/10 text-primary shadow-sm hover:bg-primary/15 hover:text-primary'
      )}
    >
      {props.label}
    </Button>
  )
}

function UsersStatusQuickFilter(props: UsersStatusQuickFilterProps) {
  const { t } = useTranslation()
  const selectedValue = props.selectedStatus || DEFAULT_USER_STATUS_FILTER
  const statusOptions = [
    ...getUserStatusOptions(t),
    { label: t('All'), value: USER_STATUS_ALL_FILTER },
  ]

  return (
    <div
      aria-label={t('Status')}
      className='flex max-w-full items-center gap-2 overflow-x-auto'
    >
      {statusOptions.map((option) => (
        <StatusFilterPill
          key={option.value}
          active={option.value === selectedValue}
          label={option.label}
          onClick={() => props.onStatusChange(option.value)}
        />
      ))}
    </div>
  )
}

export function UsersTable() {
  const { t } = useTranslation()
  const columns = useUsersColumns()
  const { refreshTrigger } = useUsers()
  const isMobile = useMediaQuery('(max-width: 640px)')

  const {
    globalFilter,
    onGlobalFilterChange,
    columnFilters,
    onColumnFiltersChange,
    pagination,
    onPaginationChange,
    ensurePageInRange,
  } = useTableUrlState({
    search: route.useSearch(),
    navigate: route.useNavigate(),
    pagination: { defaultPage: 1, defaultPageSize: isMobile ? 10 : 20 },
    globalFilter: { enabled: true, key: 'filter' },
    columnFilters: [
      { columnId: 'status', searchKey: 'status', type: 'array' },
      { columnId: 'group', searchKey: 'group', type: 'string' },
    ],
  })
  const statusFilter =
    (columnFilters.find((filter) => filter.id === 'status')?.value as
      | string[]
      | undefined) ?? []
  const groupFilter =
    (columnFilters.find((filter) => filter.id === 'group')?.value as string) ??
    ''
  const selectedStatus = statusFilter[0] ?? DEFAULT_USER_STATUS_FILTER

  // Fetch data with React Query
  const { data, isLoading, isFetching } = useQuery({
    queryKey: [
      'users',
      pagination.pageIndex + 1,
      pagination.pageSize,
      globalFilter,
      selectedStatus,
      statusFilter.length,
      groupFilter,
      refreshTrigger,
    ],
    queryFn: async () => {
      const trimmedGlobalFilter = globalFilter?.trim() ?? ''
      const userIdFilter = USER_ID_SEARCH_PATTERN.test(trimmedGlobalFilter)
        ? trimmedGlobalFilter
        : ''
      const keywordFilter = userIdFilter ? '' : trimmedGlobalFilter
      const hasFilter = Boolean(trimmedGlobalFilter)
      const requestStatus =
        selectedStatus === USER_STATUS_ALL_FILTER ? '' : selectedStatus
      const hasColumnFilter = Boolean(requestStatus) || Boolean(groupFilter)
      const params = {
        p: pagination.pageIndex + 1,
        page_size: pagination.pageSize,
      }

      const result =
        hasFilter || hasColumnFilter
          ? await searchUsers({
              ...params,
              keyword: keywordFilter,
              user_id: userIdFilter,
              status: requestStatus,
              group: groupFilter,
            })
          : await getUsers(params)

      if (!result.success) {
        toast.error(
          result.message || `Failed to ${hasFilter ? 'search' : 'load'} users`
        )
        return { items: [], total: 0 }
      }

      return {
        items: result.data?.items || [],
        total: result.data?.total || 0,
      }
    },
    placeholderData: (previousData) => previousData,
  })

  const users = data?.items || []

  const { table } = useDataTable({
    data: users,
    columns,
    enableRowSelection: true,
    columnFilters,
    globalFilter,
    pagination,
    globalFilterFn: (row, _columnId, filterValue) => {
      const searchValue = String(filterValue).toLowerCase()
      const fields = [
        row.original.id,
        row.getValue('username'),
        row.original.display_name,
        row.original.email,
      ]
      return fields.some((field) =>
        String(field || '')
          .toLowerCase()
          .includes(searchValue)
      )
    },
    onPaginationChange,
    onGlobalFilterChange,
    onColumnFiltersChange,
    manualPagination: true,
    manualFiltering: true,
    totalCount: data?.total || 0,
    ensurePageInRange,
  })

  return (
    <DataTablePage
      table={table}
      columns={columns}
      isLoading={isLoading}
      isFetching={isFetching}
      emptyTitle={t('No Users Found')}
      emptyDescription={t(
        'No users available. Try adjusting your search or filters.'
      )}
      skeletonKeyPrefix='users-skeleton'
      applyHeaderSize
      toolbarProps={{
        searchPlaceholder: t('Filter by user ID, username, name or email...'),
        onSearch: () => undefined,
        searchLoading: isFetching,
        searchButtonFirst: true,
        additionalSearch: (
          <UsersStatusQuickFilter
            selectedStatus={selectedStatus}
            onStatusChange={(value) => {
              table.getColumn('status')?.setFilterValue([value])
            }}
          />
        ),
      }}
      getRowClassName={(row, { isMobile }) => {
        if (!isDisabledUserRow(row.original)) return undefined
        return isMobile ? DISABLED_ROW_MOBILE : DISABLED_ROW_DESKTOP
      }}
      bulkActions={<DataTableBulkActions table={table} />}
    />
  )
}
