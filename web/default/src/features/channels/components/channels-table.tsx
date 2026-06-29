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
<<<<<<< HEAD
import {
  type OnChangeFn,
  type ColumnFiltersState,
  type SortingState,
  type Row,
} from '@tanstack/react-table'
import { useMediaQuery } from '@/hooks'
import { useTranslation } from 'react-i18next'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'
import { useTableUrlState } from '@/hooks/use-table-url-state'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
=======
import type { OnChangeFn, SortingState, Row } from '@tanstack/react-table'
import { Eye, EyeOff } from 'lucide-react'
import { useState, useMemo, useEffect } from 'react'
import { useTranslation } from 'react-i18next'

>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
import {
  DISABLED_ROW_DESKTOP,
  DISABLED_ROW_MOBILE,
  DataTablePage,
  DataTableViewOptions,
  useDebouncedColumnFilter,
  useDataTable,
} from '@/components/data-table'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { useMediaQuery } from '@/hooks'
import { useTableUrlState } from '@/hooks/use-table-url-state'
import { getLobeIcon } from '@/lib/lobe-icon'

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
  getChannelTypeIcon,
  getChannelTypeLabel,
} from '../lib'
import type { Channel, ChannelSortBy } from '../types'
import { ChannelCard } from './channel-card'
import { useChannelsColumns } from './channels-columns'
import { useChannels } from './channels-provider'
import { DataTableBulkActions } from './data-table-bulk-actions'

const route = getRouteApi('/_authenticated/channels/')
<<<<<<< HEAD
const ALL_FILTER_VALUE = 'all'
const QUICK_TYPE_FILTERS = [
  { label: 'OpenAI', icon: 'OpenAI.Color' },
  { label: 'Anthropic', icon: 'Claude.Color' },
] as const
const QUICK_TYPE_FILTER_LABELS = QUICK_TYPE_FILTERS.map(
  (filter) => filter.label
)
const QUICK_STATUS_FILTERS = CHANNEL_STATUS_OPTIONS as ReadonlyArray<{
  value: string
  label: string
}>
=======
const CHANNELS_COLUMN_VISIBILITY_STORAGE_KEY = 'channels:column-visibility'
const CHANNELS_VIEW_MODE_STORAGE_KEY = 'channels:view-mode'
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e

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
  return Array.isArray(value) ? value.find((item) => item !== ALL_FILTER_VALUE) : undefined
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

function ProviderFilterIcon(props: { icon: string; label: string }) {
  return (
    <span
      className='inline-flex size-3.5 shrink-0 items-center justify-center'
      title={props.label}
      aria-label={props.label}
    >
      {getLobeIcon(props.icon, 14)}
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
        props.onChange(
          !value || value === ALL_FILTER_VALUE ? undefined : value
        )
      }
    >
      <SelectTrigger className={cn('w-full sm:w-[140px] lg:w-[160px]', props.className)}>
        <SelectValue>{selectedLabel}</SelectValue>
      </SelectTrigger>
      <SelectContent alignItemWithTrigger={false}>
        <SelectGroup>
          <SelectItem value={ALL_FILTER_VALUE}>{props.fallbackLabel}</SelectItem>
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
  const {
    enableTagMode,
    idSort,
    batchMode,
    sensitiveVisible,
    setSensitiveVisible,
  } = useChannels()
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
      { columnId: 'model', searchKey: 'model', type: 'string' },
    ],
  })

  // Extract filters from column filters
  const statusFilter =
    (columnFilters.find((f) => f.id === 'status')?.value as string[]) || []
  const typeFilter = useMemo(
    () => (columnFilters.find((f) => f.id === 'type')?.value as string[]) || [],
    [columnFilters]
  )
  const groupFilter =
    (columnFilters.find((f) => f.id === 'group')?.value as string[]) || []
  const {
    value: modelFilter,
    inputValue: modelFilterInput,
    onChange: onModelFilterInputChange,
    onCompositionStart: onModelFilterCompositionStart,
    onCompositionEnd: onModelFilterCompositionEnd,
    resetInput: resetModelFilterInput,
  } = useDebouncedColumnFilter({
    columnFilters,
    columnId: 'model',
    onColumnFiltersChange,
  })

  // Determine whether to use search or regular list API
  const shouldSearch = Boolean(globalFilter?.trim() || modelFilter.trim())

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
      model: modelFilter,
      group:
        groupFilter.length > 0 && !groupFilter.includes('all')
          ? groupFilter[0]
          : undefined,
      status:
        statusFilter.length > 0 && !statusFilter.includes('all')
          ? statusFilter[0]
          : undefined,
      type:
        typeFilter.length > 0 && !typeFilter.includes('all')
          ? Number(typeFilter[0])
          : undefined,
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
          model: modelFilter,
          group:
            groupFilter.length > 0 && !groupFilter.includes('all')
              ? groupFilter[0]
              : undefined,
          status:
            statusFilter.length > 0 && !statusFilter.includes('all')
              ? statusFilter[0]
              : undefined,
          type:
            typeFilter.length > 0 && !typeFilter.includes('all')
              ? Number(typeFilter[0])
              : undefined,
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
          status:
            statusFilter.length > 0 && !statusFilter.includes('all')
              ? statusFilter[0]
              : undefined,
          type:
            typeFilter.length > 0 && !typeFilter.includes('all')
              ? Number(typeFilter[0])
              : undefined,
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
  const typeCounts = data?.data?.type_counts

  // Columns configuration
  const columns = useChannelsColumns({ enableSelection: batchMode })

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
    columnVisibilityStorageKey: CHANNELS_COLUMN_VISIBILITY_STORAGE_KEY,
    columnFilters,
    pagination,
    globalFilter,
    enableRowSelection: batchMode
      ? (row: Row<Channel>) => !isTagAggregateRow(row.original)
      : false,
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

  useEffect(() => {
    if (!batchMode) {
      table.resetRowSelection()
    }
  }, [batchMode, table])

  // Prepare filter options from existing channel types only.
  const typeFilterOptions = useMemo(() => {
    const counts = typeCounts || {}
    const typeIds = Object.entries(counts)
      .map(([type, count]) => ({
        type: Number(type),
        count: Number(count) || 0,
      }))
      .filter((item) => item.type > 0 && item.count > 0)
      .sort((a, b) => {
        const labelA = t(getChannelTypeLabel(a.type))
        const labelB = t(getChannelTypeLabel(b.type))
        return labelA.localeCompare(labelB)
      })

    const selectedType = typeFilter.find((value) => value !== 'all')
    if (selectedType) {
      const selectedTypeId = Number(selectedType)
      const alreadyIncluded = typeIds.some(
        (item) => item.type === selectedTypeId
      )
      if (selectedTypeId > 0 && !alreadyIncluded) {
        typeIds.push({
          type: selectedTypeId,
          count: Number(counts[selectedType]) || 0,
        })
      }
    }

    const totalTypes = Object.values(counts).reduce(
      (sum, count) => sum + (Number(count) || 0),
      0
    )

    return [
      {
        label: 'All Types',
        value: 'all',
        count: totalTypes,
      },
      ...typeIds.map((item) => {
        const iconName = getChannelTypeIcon(item.type)
        return {
          label: getChannelTypeLabel(item.type),
          value: String(item.type),
          count: item.count,
          iconNode: getLobeIcon(`${iconName}.Color`, 16),
        }
      }),
    ]
  }, [t, typeCounts, typeFilter])

  const groupFilterOptions = [
    { label: t('All Groups'), value: 'all' },
    ...groupOptions.map((option) => ({
      ...option,
      label: sensitiveVisible ? option.label : '••••',
    })),
  ]

  const statusFilterValue = getSingleFilterValue(columnFilters, 'status')
  const groupFilterValue = getSingleFilterValue(columnFilters, 'group')
  const selectedStatusValue = statusFilterValue ?? ALL_FILTER_VALUE
  const selectedQuickTypeLabel = useMemo(
    () =>
      QUICK_TYPE_FILTER_LABELS.find((label) => {
        const matchedOption = typeFilterOptions.find(
          (option) => option.label === label
        )
        return matchedOption && typeFilter.includes(matchedOption.value)
      }) ?? null,
    [typeFilter, typeFilterOptions]
  )

  const handleQuickTypeFilter = (
    label: (typeof QUICK_TYPE_FILTER_LABELS)[number]
  ) => {
    const matchedOption = typeFilterOptions.find((option) => option.label === label)
    if (!matchedOption || matchedOption.value === ALL_FILTER_VALUE) {
      return
    }

    setSingleFilterValue(
      onColumnFiltersChange,
      'type',
      selectedQuickTypeLabel === label ? undefined : matchedOption.value
    )
  }

  const handleQuickStatusFilter = (value: string) => {
    setSingleFilterValue(
      onColumnFiltersChange,
      'status',
      value === ALL_FILTER_VALUE || selectedStatusValue === value
        ? undefined
        : value
    )
  }

  const customToolbar = (
    <div className='flex flex-wrap items-center gap-2 sm:gap-3'>
      <Input
        placeholder={t('Filter by name, ID, or key...')}
        value={globalFilter ?? ''}
        onChange={(event) => onGlobalFilterChange?.(event.target.value)}
        className='w-full sm:w-[240px] lg:w-[320px]'
      />

      <Input
        placeholder={t('Filter by model...')}
        value={modelFilterInput}
        onChange={onModelFilterInputChange}
        onCompositionStart={onModelFilterCompositionStart}
        onCompositionEnd={onModelFilterCompositionEnd}
        className='w-full sm:w-[180px] lg:w-[220px]'
      />

      <div className='flex flex-wrap items-center gap-2'>
        {QUICK_TYPE_FILTERS.map((filter) => (
          <FilterPill
            key={filter.label}
            active={selectedQuickTypeLabel === filter.label}
            onClick={() => handleQuickTypeFilter(filter.label)}
          >
            <span className='inline-flex items-center gap-1.5'>
              <ProviderFilterIcon
                icon={filter.icon}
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
          modelFilter.trim() ||
          statusFilterValue ||
          groupFilterValue ||
          selectedQuickTypeLabel) && (
          <Button
            variant='ghost'
            onClick={() => {
              onGlobalFilterChange?.('')
              onColumnFiltersChange([])
              resetModelFilterInput()
            }}
            className='text-muted-foreground hover:text-foreground gap-1 px-2'
          >
            {t('Reset')}
          </Button>
        )}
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
      enableCardView
      viewModeStorageKey={CHANNELS_VIEW_MODE_STORAGE_KEY}
      renderCard={(row, { isSelected }) => (
        <ChannelCard row={row} isSelected={isSelected} />
      )}
      cardGridClassName='grid grid-cols-1 gap-3 sm:gap-4 lg:grid-cols-3'
      applyHeaderSize
<<<<<<< HEAD
      toolbar={customToolbar}
      getRowClassName={(row, { isMobile }) =>
        isDisabledChannelRow(row.original)
          ? isMobile
            ? DISABLED_ROW_MOBILE
            : DISABLED_ROW_DESKTOP
          : undefined
      }
      bulkActions={<DataTableBulkActions table={table} />}
=======
      toolbarProps={{
        searchPlaceholder: t('Filter by name, ID, or key...'),
        searchDebounceMs: 500,
        onReset: () => {
          resetModelFilterInput()
        },
        additionalSearch: (
          <Input
            placeholder={t('Filter by model...')}
            value={modelFilterInput}
            onChange={onModelFilterInputChange}
            onCompositionStart={onModelFilterCompositionStart}
            onCompositionEnd={onModelFilterCompositionEnd}
            className='w-full sm:w-[150px] lg:w-[180px]'
          />
        ),
        filters: [
          {
            columnId: 'status',
            title: t('Status'),
            options: [...CHANNEL_STATUS_OPTIONS],
            singleSelect: true,
          },
          {
            columnId: 'type',
            title: t('Type'),
            options: typeFilterOptions,
            singleSelect: true,
          },
          {
            columnId: 'group',
            title: t('Group'),
            options: groupFilterOptions,
            singleSelect: true,
          },
        ],
        preActions: (
          <Tooltip>
            <TooltipTrigger
              render={
                <Button
                  variant='ghost'
                  size='icon'
                  onClick={() => setSensitiveVisible(!sensitiveVisible)}
                  aria-label={sensitiveVisible ? t('Hide') : t('Show')}
                  className='text-muted-foreground hover:text-foreground size-8'
                />
              }
            >
              {sensitiveVisible ? <Eye /> : <EyeOff />}
            </TooltipTrigger>
            <TooltipContent>
              {sensitiveVisible ? t('Hide') : t('Show')}
            </TooltipContent>
          </Tooltip>
        ),
      }}
      getRowClassName={(row, { isMobile }) => {
        if (!isDisabledChannelRow(row.original)) {
          return undefined
        }
        if (isMobile) {
          return DISABLED_ROW_MOBILE
        }
        return DISABLED_ROW_DESKTOP
      }}
      bulkActions={batchMode ? <DataTableBulkActions table={table} /> : null}
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
    />
  )
}
