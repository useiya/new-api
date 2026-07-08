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
import { useMemo, useState } from 'react'
import {
  CalendarDays,
  CalendarIcon,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Clock,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'
import type { DateRange } from 'react-day-picker'
import dayjs from '@/lib/dayjs'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'

interface CompactDateTimeRangePickerProps {
  start?: Date
  end?: Date
  onChange: (range: { start?: Date; end?: Date }) => void
  className?: string
}

interface MonthCell {
  key: string
  date?: Date
}

function toDateRange(start?: Date, end?: Date): DateRange | undefined {
  if (!start && !end) return undefined
  return { from: start, to: end }
}

function toTimeValue(date?: Date, fallback = '00:00:00'): string {
  return date ? dayjs(date).format('HH:mm:ss') : fallback
}

function mergeDateAndTime(date: Date, time: string): Date {
  const [hour = 0, minute = 0, second = 0] = time
    .split(':')
    .map((part) => Number(part))

  return dayjs(date)
    .hour(Number.isNaN(hour) ? 0 : hour)
    .minute(Number.isNaN(minute) ? 0 : minute)
    .second(Number.isNaN(second) ? 0 : second)
    .millisecond(0)
    .toDate()
}

function isSameDay(a?: Date, b?: Date): boolean {
  return Boolean(a && b && dayjs(a).isSame(b, 'day'))
}

function isDayBetween(date: Date, from?: Date, to?: Date): boolean {
  if (!from || !to) return false
  return (
    dayjs(date).isAfter(dayjs(from), 'day') &&
    dayjs(date).isBefore(dayjs(to), 'day')
  )
}

function monthCells(month: dayjs.Dayjs): MonthCell[] {
  const monthStart = month.startOf('month')
  const monthKey = monthStart.format('YYYY-MM')
  const leadingBlanks = monthStart.day()
  const daysInMonth = monthStart.daysInMonth()
  const cells: MonthCell[] = Array.from(
    { length: leadingBlanks },
    (_, blank) => ({ key: `${monthKey}-leading-${blank}` })
  )

  for (let day = 1; day <= daysInMonth; day += 1) {
    const date = monthStart.date(day)
    cells.push({ key: date.format('YYYY-MM-DD'), date: date.toDate() })
  }

  const trailingBlanks = (7 - (cells.length % 7)) % 7
  cells.push(
    ...Array.from({ length: trailingBlanks }, (_, blank) => ({
      key: `${monthKey}-trailing-${blank}`,
    }))
  )
  return cells
}

export function CompactDateTimeRangePicker({
  start,
  end,
  onChange,
  className,
}: CompactDateTimeRangePickerProps) {
  const { t, i18n } = useTranslation()
  const [open, setOpen] = useState(false)
  const [draftRange, setDraftRange] = useState<DateRange | undefined>(
    toDateRange(start, end)
  )
  const [draftStartTime, setDraftStartTime] = useState(toTimeValue(start))
  const [draftEndTime, setDraftEndTime] = useState(
    toTimeValue(end, '23:59:59')
  )
  const [visibleMonth, setVisibleMonth] = useState(() =>
    dayjs(start ?? new Date()).startOf('month')
  )

  const label = useMemo(() => {
    if (!start && !end) return t('Date Range')
    const startText = start ? dayjs(start).format('YYYY-MM-DD HH:mm') : '-'
    const endText = end ? dayjs(end).format('YYYY-MM-DD HH:mm') : '-'
    return `${startText} ~ ${endText}`
  }, [end, start, t])

  const handleOpenChange = (nextOpen: boolean) => {
    if (nextOpen) {
      setDraftRange(toDateRange(start, end))
      setDraftStartTime(toTimeValue(start))
      setDraftEndTime(toTimeValue(end, '23:59:59'))
      setVisibleMonth(dayjs(start ?? new Date()).startOf('month'))
    }
    setOpen(nextOpen)
  }

  const commitDraft = (
    range: DateRange | undefined,
    startTime = draftStartTime,
    endTime = draftEndTime
  ) => {
    if (!range?.from || !range?.to) return
    onChange({
      start: mergeDateAndTime(range.from, startTime),
      end: mergeDateAndTime(range.to, endTime),
    })
  }

  const handleRangeSelect = (range: DateRange | undefined) => {
    setDraftRange(range)
    commitDraft(range)
  }

  const handleDayClick = (date: Date) => {
    if (!draftRange?.from || draftRange.to) {
      setDraftRange({ from: date, to: undefined })
      return
    }

    const nextRange = dayjs(date).isBefore(draftRange.from, 'day')
      ? { from: date, to: draftRange.from }
      : { from: draftRange.from, to: date }

    handleRangeSelect(nextRange)
  }

  const handleStartTimeChange = (value: string) => {
    setDraftStartTime(value)
    commitDraft(draftRange, value, draftEndTime)
  }

  const handleEndTimeChange = (value: string) => {
    setDraftEndTime(value)
    commitDraft(draftRange, draftStartTime, value)
  }

  const applyPreset = (kind: 'today' | '7d' | 'week' | '30d' | 'month') => {
    const now = dayjs()
    const presets = {
      today: {
        start: now.startOf('day').toDate(),
        end: now.endOf('day').toDate(),
      },
      '7d': {
        start: now.subtract(6, 'day').startOf('day').toDate(),
        end: now.endOf('day').toDate(),
      },
      week: {
        start: now.startOf('week').toDate(),
        end: now.endOf('week').toDate(),
      },
      '30d': {
        start: now.subtract(29, 'day').startOf('day').toDate(),
        end: now.endOf('day').toDate(),
      },
      month: {
        start: now.startOf('month').toDate(),
        end: now.endOf('month').toDate(),
      },
    }
    const range = presets[kind]
    setDraftRange(toDateRange(range.start, range.end))
    setDraftStartTime(toTimeValue(range.start))
    setDraftEndTime(toTimeValue(range.end))
    onChange(range)
    setOpen(false)
  }

  const startDateText = draftRange?.from
    ? dayjs(draftRange.from).format('YYYY-MM-DD')
    : '---- -- --'
  const endDateText = draftRange?.to
    ? dayjs(draftRange.to).format('YYYY-MM-DD')
    : '---- -- --'
  const weekdayLabels = Array.from({ length: 7 }, (_, index) => {
    const date = new Date(2026, 5, index + 7)
    return {
      key: dayjs(date).format('YYYY-MM-DD'),
      label: new Intl.DateTimeFormat(i18n.language, {
        weekday: 'narrow',
      }).format(date),
    }
  })

  const renderMonthPanel = (month: dayjs.Dayjs, offset: number) => {
    const setPanelMonth = (nextMonth: dayjs.Dayjs) => {
      setVisibleMonth(nextMonth.startOf('month').subtract(offset, 'month'))
    }

    const title = i18n.language.startsWith('zh')
      ? month.format('YYYY年 M月')
      : month.format('MMMM YYYY')

    return (
      <div className='flex min-w-0 flex-col gap-3'>
        <div className='grid grid-cols-[auto_auto_1fr_auto_auto] items-center gap-1'>
          <button
            type='button'
            className='text-muted-foreground hover:text-foreground flex size-7 items-center justify-center rounded-md'
            onClick={() => setPanelMonth(month.subtract(1, 'year'))}
            aria-label={t('Previous year')}
          >
            <ChevronsLeft className='size-4' />
          </button>
          <button
            type='button'
            className='text-muted-foreground hover:text-foreground flex size-7 items-center justify-center rounded-md'
            onClick={() => setPanelMonth(month.subtract(1, 'month'))}
            aria-label={t('Previous month')}
          >
            <ChevronLeft className='size-4' />
          </button>
          <div className='text-center text-base font-semibold tabular-nums'>
            {title}
          </div>
          <button
            type='button'
            className='text-muted-foreground hover:text-foreground flex size-7 items-center justify-center rounded-md'
            onClick={() => setPanelMonth(month.add(1, 'month'))}
            aria-label={t('Next month')}
          >
            <ChevronRight className='size-4' />
          </button>
          <button
            type='button'
            className='text-muted-foreground hover:text-foreground flex size-7 items-center justify-center rounded-md'
            onClick={() => setPanelMonth(month.add(1, 'year'))}
            aria-label={t('Next year')}
          >
            <ChevronsRight className='size-4' />
          </button>
        </div>

        <div className='grid grid-cols-7 border-b pb-2 text-center text-xs font-semibold text-muted-foreground'>
          {weekdayLabels.map((weekday) => (
            <div key={weekday.key}>{weekday.label}</div>
          ))}
        </div>

        <div className='grid grid-cols-7 gap-y-1 text-center text-sm tabular-nums'>
          {monthCells(month).map((cell) => {
            const date = cell.date
            if (!date) {
              return <div key={cell.key} className='h-8' />
            }

            const selectedStart = isSameDay(date, draftRange?.from)
            const selectedEnd = isSameDay(date, draftRange?.to)
            const inRange = isDayBetween(date, draftRange?.from, draftRange?.to)

            return (
              <button
                key={cell.key}
                type='button'
                className={cn(
                  'mx-auto flex size-8 items-center justify-center rounded-md hover:bg-muted',
                  inRange && 'w-full rounded-none bg-blue-50',
                  (selectedStart || selectedEnd) &&
                    'bg-primary text-primary-foreground hover:bg-primary hover:text-primary-foreground'
                )}
                onClick={() => handleDayClick(date)}
              >
                {dayjs(date).date()}
              </button>
            )
          })}
        </div>
      </div>
    )
  }

  return (
    <Popover open={open} onOpenChange={handleOpenChange}>
      <PopoverTrigger
        render={
          <Button
            type='button'
            variant='outline'
            className={cn(
              'w-full justify-start gap-2 px-2.5 text-sm leading-5 font-normal tabular-nums',
              !start && !end && 'text-muted-foreground',
              className
            )}
          />
        }
      >
        <CalendarDays className='text-muted-foreground size-4 shrink-0' />
        <span className='truncate'>{label}</span>
      </PopoverTrigger>
      <PopoverContent
        align='start'
        className='w-[min(380px,calc(100vw-1rem))] overflow-hidden p-0'
      >
        <div className='flex flex-col'>
          <div className='p-3'>
            {renderMonthPanel(visibleMonth, 0)}
          </div>

          <div className='border-border grid gap-0 border-t'>
            <div className='flex min-w-0 items-center gap-2 px-4 py-2.5'>
              <CalendarIcon className='text-foreground size-4 shrink-0' />
              <span className='text-sm font-semibold tabular-nums'>
                {startDateText}
              </span>
              <Clock className='text-muted-foreground ml-auto size-4 shrink-0' />
              <Input
                type='time'
                step='1'
                value={draftStartTime}
                onChange={(event) => handleStartTimeChange(event.target.value)}
                className='h-7 w-[96px] border-0 bg-transparent p-0 text-sm shadow-none focus-visible:ring-0'
              />
            </div>
            <div className='border-border flex min-w-0 items-center gap-2 border-t px-4 py-2.5'>
              <CalendarIcon className='text-foreground size-4 shrink-0' />
              <span className='text-sm font-semibold tabular-nums'>
                {endDateText}
              </span>
              <Clock className='text-muted-foreground ml-auto size-4 shrink-0' />
              <Input
                type='time'
                step='1'
                value={draftEndTime}
                onChange={(event) => handleEndTimeChange(event.target.value)}
                className='h-7 w-[96px] border-0 bg-transparent p-0 text-sm shadow-none focus-visible:ring-0'
              />
            </div>
          </div>

          <div className='border-border grid grid-cols-2 gap-2 border-t p-2 sm:grid-cols-5'>
            <Button
              type='button'
              variant='secondary'
              size='sm'
              className='h-8 rounded-lg px-2 text-xs font-semibold'
              onClick={() => applyPreset('today')}
            >
              {t('Today')}
            </Button>
            <Button
              type='button'
              variant='secondary'
              size='sm'
              className='h-8 rounded-lg px-2 text-xs font-semibold'
              onClick={() => applyPreset('7d')}
            >
              {t('Last 7 days')}
            </Button>
            <Button
              type='button'
              variant='secondary'
              size='sm'
              className='h-8 rounded-lg px-2 text-xs font-semibold'
              onClick={() => applyPreset('week')}
            >
              {t('Current week')}
            </Button>
            <Button
              type='button'
              variant='secondary'
              size='sm'
              className='h-8 rounded-lg px-2 text-xs font-semibold'
              onClick={() => applyPreset('30d')}
            >
              {t('Last 30 days')}
            </Button>
            <Button
              type='button'
              variant='secondary'
              size='sm'
              className='h-8 rounded-lg px-2 text-xs font-semibold'
              onClick={() => applyPreset('month')}
            >
              {t('Current month')}
            </Button>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  )
}
