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
import { useState, useMemo } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { getRouteApi } from '@tanstack/react-router'
import type {
  OnChangeFn,
  ColumnFiltersState,
  SortingState,
  Row,
} from '@tanstack/react-table'
import { useTranslation } from 'react-i18next'
import { Boxes, type LucideIcon } from 'lucide-react'

import {
  DISABLED_ROW_DESKTOP,
  DISABLED_ROW_MOBILE,
  DataTablePage,
  DataTableViewOptions,
  useDataTable,
} from '@/components/data-table'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useMediaQuery } from '@/hooks'
import { useTableUrlState } from '@/hooks/use-table-url-state'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import { getChannels, searchChannels, getGroups } from '../api'
import {
  DEFAULT_PAGE_SIZE,
  CHANNEL_STATUS,
  CHANNEL_STATUS_OPTIONS,
} from '../constants'
import {
  channelsQueryKeys,
  aggregateChannelsByTag,
  isTagAggregateRow,
} from '../lib'
import type { Channel, ChannelSortBy } from '../types'
import { useChannelsColumns } from './channels-columns'
import { useChannels } from './channels-provider'
import { DataTableBulkActions } from './data-table-bulk-actions'

const route = getRouteApi('/_authenticated/channels/')
const ALL_FILTER_VALUE = 'all'
const DEFAULT_STATUS_FILTER_VALUE = 'enabled'
const QUICK_TYPE_OTHER_VALUE = 'other'
const QUICK_TYPE_OTHER_EXCLUDED_TYPES = '1,14,24'
const QUICK_TYPE_FILTERS = [
  {
    label: 'OpenAI',
    value: '1',
    icon: 'OpenAI.Color',
    LucideIcon: undefined,
  },
  {
    label: 'Anthropic',
    value: '14',
    icon: 'Claude.Color',
    LucideIcon: undefined,
  },
  {
    label: 'Gemini',
    value: '24',
    icon: 'Gemini.Color',
    LucideIcon: undefined,
  },
  {
    label: 'Other',
    value: QUICK_TYPE_OTHER_VALUE,
    icon: undefined,
    LucideIcon: Boxes,
  },
] as const
const QUICK_STATUS_FILTERS = CHANNEL_STATUS_OPTIONS as ReadonlyArray<{
  value: string
  label: string
}>

const CHANNEL_SORTABLE_COLUMNS = new Set<ChannelSortBy>([
  'id',
  'name',
  'priority',
  'balance',
  'response_time',
  'test_time',
])

function isDisabledChannelRow(channel: Channel) {
  return (
    !isTagAggregateRow(channel) && channel.status !== CHANNEL_STATUS.ENABLED
  )
}

function getSingleFilterValue(
  columnFilters: ColumnFiltersState,
  columnId: string
): string | undefined {
  const value = columnFilters.find((filter) => filter.id === columnId)?.value
  return Array.isArray(value) ? value[0] : undefined
}

function setSingleFilterValue(
  onColumnFiltersChange: OnChangeFn<ColumnFiltersState>,
  columnId: string,
  value: string | undefined
) {
  onColumnFiltersChange((previous) => {
    const filters = previous.filter((filter) => filter.id !== columnId)
    return value ? [...filters, { id: columnId, value: [value] }] : filters
  })
}

function FilterPill(props: {
  active: boolean
  children: React.ReactNode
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
      {props.children}
    </Button>
  )
}

function ProviderFilterIcon(props: {
  icon?: string
  LucideIcon?: LucideIcon
  label: string
}) {
  const Icon = props.LucideIcon

  return (
    <span
      className='inline-flex size-3.5 shrink-0 items-center justify-center'
      title={props.label}
      aria-label={props.label}
    >
      {Icon ? <Icon className='size-3.5' aria-hidden='true' /> : null}
      {!Icon ? getLobeIcon(props.icon, 14) : null}
    </span>
  )
}

function ChannelsFilterSelect(props: {
  value?: string
  fallbackLabel: string
  options: { value: string; label: string }[]
  onChange: (value: string | undefined) => void
  className?: string
}) {
  const selectedLabel =
    props.options.find((option) => option.value === props.value)?.label ??
    props.fallbackLabel

  return (
    <Select
      value={props.value || ALL_FILTER_VALUE}
      onValueChange={(value) =>
        props.onChange(!value || value === ALL_FILTER_VALUE ? undefined : value)
      }
    >
      <SelectTrigger
        className={cn('w-full sm:w-[140px] lg:w-[160px]', props.className)}
      >
        <SelectValue>{selectedLabel}</SelectValue>
      </SelectTrigger>
      <SelectContent alignItemWithTrigger={false}>
        <SelectGroup>
          <SelectItem value={ALL_FILTER_VALUE}>
            {props.fallbackLabel}
          </SelectItem>
          {props.options.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectGroup>
      </SelectContent>
    </Select>
  )
}

export function ChannelsTable() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const { enableTagMode, idSort } = useChannels()
  const isMobile = useMediaQuery('(max-width: 640px)')

  // Table state
  const [sorting, setSorting] = useState<SortingState>([])

  // URL state management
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
    pagination: {
      defaultPage: 1,
      defaultPageSize: isMobile ? 10 : DEFAULT_PAGE_SIZE,
    },
    globalFilter: { enabled: true, key: 'filter' },
    columnFilters: [
      { columnId: 'status', searchKey: 'status', type: 'array' },
      { columnId: 'type', searchKey: 'type', type: 'array' },
      { columnId: 'group', searchKey: 'group', type: 'array' },
    ],
  })

  // Extract filters from column filters
  const typeFilter = useMemo(
    () => (columnFilters.find((f) => f.id === 'type')?.value as string[]) || [],
    [columnFilters]
  )
  const selectedTypeFilterValue =
    typeFilter.find((value) => value !== ALL_FILTER_VALUE) ?? null
  const typeFilterParams = useMemo(() => {
    if (!selectedTypeFilterValue) {
      return {}
    }

    if (selectedTypeFilterValue === QUICK_TYPE_OTHER_VALUE) {
      return { type_not_in: QUICK_TYPE_OTHER_EXCLUDED_TYPES }
    }

    const typeId = Number(selectedTypeFilterValue)
    if (!Number.isFinite(typeId)) {
      return {}
    }

    return { type: typeId }
  }, [selectedTypeFilterValue])
  const groupFilter =
    (columnFilters.find((f) => f.id === 'group')?.value as string[]) || []
  const statusFilterValue = getSingleFilterValue(columnFilters, 'status')
  const activeStatusFilterValue =
    statusFilterValue === ALL_FILTER_VALUE
      ? undefined
      : (statusFilterValue ?? DEFAULT_STATUS_FILTER_VALUE)
  // Determine whether to use search or regular list API
  const shouldSearch = Boolean(globalFilter?.trim())

  const sortParams = useMemo(() => {
    const activeSort = sorting[0]
    if (
      !activeSort ||
      !CHANNEL_SORTABLE_COLUMNS.has(activeSort.id as ChannelSortBy)
    ) {
      return {}
    }

    return {
      sort_by: activeSort.id as ChannelSortBy,
      sort_order: activeSort.desc ? 'desc' : 'asc',
    } as const
  }, [sorting])

  const handleSortingChange: OnChangeFn<SortingState> = (updater) => {
    setSorting((previous) => {
      const next = typeof updater === 'function' ? updater(previous) : updater
      if (pagination.pageIndex > 0) {
        onPaginationChange({ ...pagination, pageIndex: 0 })
      }
      return next
    })
  }

  // Fetch groups for filter
  const { data: groupsData } = useQuery({
    queryKey: ['groups'],
    queryFn: getGroups,
  })

  const groupOptions = useMemo(
    () =>
      (groupsData?.data || []).map((g) => ({
        label: g,
        value: g,
      })),
    [groupsData]
  )

  // Fetch channels data
  // eslint-disable-next-line @tanstack/query/exhaustive-deps
  const { data, isLoading, isFetching } = useQuery({
    queryKey: channelsQueryKeys.list({
      keyword: globalFilter,
      group:
        groupFilter.length > 0 && !groupFilter.includes('all')
          ? groupFilter[0]
          : undefined,
      status: activeStatusFilterValue,
      ...typeFilterParams,
      tag_mode: enableTagMode,
      id_sort: idSort,
      ...sortParams,
      p: pagination.pageIndex + 1,
      page_size: pagination.pageSize,
    }),
    queryFn: async () => {
      if (shouldSearch) {
        return searchChannels({
          keyword: globalFilter,
          group:
            groupFilter.length > 0 && !groupFilter.includes('all')
              ? groupFilter[0]
              : undefined,
          status: activeStatusFilterValue,
          ...typeFilterParams,
          tag_mode: enableTagMode,
          id_sort: idSort,
          ...sortParams,
          p: pagination.pageIndex + 1,
          page_size: pagination.pageSize,
        })
      } else {
        return getChannels({
          group:
            groupFilter.length > 0 && !groupFilter.includes('all')
              ? groupFilter[0]
              : undefined,
          status: activeStatusFilterValue,
          ...typeFilterParams,
          tag_mode: enableTagMode,
          id_sort: idSort,
          ...sortParams,
          p: pagination.pageIndex + 1,
          page_size: pagination.pageSize,
        })
      }
    },
    placeholderData: (previousData) => previousData,
  })

  // Apply tag aggregation if tag mode is enabled
  const channels = useMemo(() => {
    const rawChannels = data?.data?.items || []

    if (enableTagMode && rawChannels.length > 0) {
      return aggregateChannelsByTag(rawChannels)
    }

    return rawChannels
  }, [data, enableTagMode])

  const totalCount = data?.data?.total || 0

  // Columns configuration
  const columns = useChannelsColumns()

  // React Table instance
  const { table } = useDataTable({
    data: channels,
    columns,
    totalCount,
    sorting,
    initialColumnVisibility: {
      models: false,
      tag: false,
    },
    columnFilters,
    pagination,
    globalFilter,
    enableRowSelection: (row: Row<Channel>) => !isTagAggregateRow(row.original),
    onSortingChange: handleSortingChange,
    onColumnFiltersChange,
    onPaginationChange,
    onGlobalFilterChange,
    getSubRows: (row: Channel & { children?: Channel[] }) => row.children,
    manualPagination: true,
    manualSorting: true,
    manualFiltering: true,
    withExpandedRowModel: true,
    ensurePageInRange,
  })

  const groupFilterOptions = [
    { label: t('All Groups'), value: 'all' },
    ...groupOptions,
  ]

  const groupFilterValue = getSingleFilterValue(columnFilters, 'group')
  const selectedStatusValue = statusFilterValue ?? DEFAULT_STATUS_FILTER_VALUE
  const selectedQuickTypeValue = QUICK_TYPE_FILTERS.some(
    (filter) => filter.value === selectedTypeFilterValue
  )
    ? selectedTypeFilterValue
    : null

  const handleQuickTypeFilter = (
    value: (typeof QUICK_TYPE_FILTERS)[number]['value']
  ) => {
    setSingleFilterValue(
      onColumnFiltersChange,
      'type',
      selectedQuickTypeValue === value ? undefined : value
    )
  }

  const handleQuickStatusFilter = (value: string) => {
    setSingleFilterValue(
      onColumnFiltersChange,
      'status',
      value === ALL_FILTER_VALUE || selectedStatusValue === value
        ? ALL_FILTER_VALUE
        : value
    )
  }

  const handleSearch = () => {
    if (pagination.pageIndex > 0) {
      onPaginationChange({ ...pagination, pageIndex: 0 })
    }
    queryClient.invalidateQueries({ queryKey: channelsQueryKeys.lists() })
  }

  const customToolbar = (
    <div className='flex flex-wrap items-center gap-2 sm:gap-3'>
      <Input
        placeholder={t('Filter by name, ID, or key...')}
        value={globalFilter ?? ''}
        onChange={(event) => onGlobalFilterChange?.(event.target.value)}
        className='w-full sm:w-[240px] lg:w-[320px]'
      />

      <div className='flex flex-wrap items-center gap-2'>
        {QUICK_TYPE_FILTERS.map((filter) => (
          <FilterPill
            key={filter.label}
            active={selectedQuickTypeValue === filter.value}
            onClick={() => handleQuickTypeFilter(filter.value)}
          >
            <span className='inline-flex items-center gap-1.5'>
              <ProviderFilterIcon
                icon={filter.icon}
                LucideIcon={filter.LucideIcon}
                label={filter.label}
              />
              <span>{t(filter.label)}</span>
            </span>
          </FilterPill>
        ))}
      </div>

      <div className='flex flex-wrap items-center gap-2'>
        {QUICK_STATUS_FILTERS.map((option) => (
          <FilterPill
            key={option.value}
            active={selectedStatusValue === option.value}
            onClick={() => handleQuickStatusFilter(option.value)}
          >
            {t(option.label)}
          </FilterPill>
        ))}
      </div>

      <ChannelsFilterSelect
        value={groupFilterValue}
        fallbackLabel={t('All Groups')}
        options={groupFilterOptions
          .filter((option) => option.value !== ALL_FILTER_VALUE)
          .map((option) => ({
            value: option.value,
            label: option.label,
          }))}
        onChange={(value) =>
          setSingleFilterValue(onColumnFiltersChange, 'group', value)
        }
      />

      <div className='ms-auto flex shrink-0 items-center gap-1.5 sm:gap-2'>
        {(globalFilter?.trim() ||
          statusFilterValue ||
          groupFilterValue ||
          selectedQuickTypeValue) && (
          <Button
            variant='ghost'
            onClick={() => {
              onGlobalFilterChange?.('')
              onColumnFiltersChange([])
            }}
            className='text-muted-foreground hover:text-foreground gap-1 px-2'
          >
            {t('Reset')}
          </Button>
        )}
        <Button onClick={handleSearch}>{t('Search')}</Button>
        <DataTableViewOptions table={table} />
      </div>
    </div>
  )

  return (
    <DataTablePage
      table={table}
      columns={columns}
      isLoading={isLoading}
      isFetching={isFetching}
      emptyTitle={t('No Channels Found')}
      emptyDescription={t(
        'No channels available. Create your first channel to get started.'
      )}
      skeletonKeyPrefix='channel-skeleton'
      applyHeaderSize
      toolbar={customToolbar}
      getRowClassName={(row, { isMobile }) => {
        if (!isDisabledChannelRow(row.original)) return undefined
        return isMobile ? DISABLED_ROW_MOBILE : DISABLED_ROW_DESKTOP
      }}
      bulkActions={<DataTableBulkActions table={table} />}
    />
  )
}
