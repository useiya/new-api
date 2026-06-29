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
import { useMemo, type ReactNode } from 'react'
import type { TFunction } from 'i18next'
import { Bell, Megaphone, X } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { RichContent } from '@/components/rich-content'
import { getAnnouncementColorClass } from '@/lib/colors'
import { formatDateTimeObject } from '@/lib/time'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
<<<<<<< HEAD
import { Markdown } from '@/components/ui/markdown'
=======
import {
  Popover,
  PopoverContent,
  PopoverHeader,
  PopoverTitle,
  PopoverTrigger,
} from '@/components/ui/popover'
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
import { ScrollArea } from '@/components/ui/scroll-area'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'

interface AnnouncementItem {
<<<<<<< HEAD
  id?: string | number
=======
  id?: number | string
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
  type?: string
  content?: string
  extra?: string
  publishDate?: string | Date
}

type NotificationCategory = 'model' | 'group' | 'notice'

interface TimelineItem {
  key: string
  type?: string
  category: NotificationCategory
  content: string
  extra?: string
  publishDate?: string | Date
  unread?: boolean
}

interface NotificationPopoverProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  unreadCount: number
  activeTab: 'notice' | 'announcements'
  onTabChange: (tab: 'notice' | 'announcements') => void
  notice: string
  announcements: AnnouncementItem[]
  loading: boolean
  className?: string
}

/**
 * Get relative time string from a date
 */
function getRelativeTime(publishDate: string | Date, t: TFunction): string {
  if (!publishDate) return ''

  const now = new Date()
  const pubDate = new Date(publishDate)

  // If invalid date, return original string
  if (Number.isNaN(pubDate.getTime())) {
    return typeof publishDate === 'string' ? publishDate : ''
  }

  const diffMs = now.getTime() - pubDate.getTime()
  const diffSeconds = Math.floor(diffMs / 1000)
  const diffMinutes = Math.floor(diffSeconds / 60)
  const diffHours = Math.floor(diffMinutes / 60)
  const diffDays = Math.floor(diffHours / 24)
  const diffWeeks = Math.floor(diffDays / 7)
  const diffMonths = Math.floor(diffDays / 30)
  const diffYears = Math.floor(diffDays / 365)

  // If future time, show specific date
  if (diffMs < 0) return formatDateTimeObject(pubDate)

  // Return relative time based on difference
  if (diffSeconds < 60) return t('Just now')
  if (diffMinutes < 60) {
    return diffMinutes === 1
      ? t('1 minute ago')
      : t('{{count}} minutes ago', { count: diffMinutes })
  }
  if (diffHours < 24) {
    return diffHours === 1
      ? t('1 hour ago')
      : t('{{count}} hours ago', { count: diffHours })
  }
  if (diffDays < 7) {
    return diffDays === 1
      ? t('1 day ago')
      : t('{{count}} days ago', { count: diffDays })
  }
  if (diffWeeks < 4) {
    return diffWeeks === 1
      ? t('1 week ago')
      : t('{{count}} weeks ago', { count: diffWeeks })
  }
  if (diffMonths < 12) {
    return diffMonths === 1
      ? t('1 month ago')
      : t('{{count}} months ago', { count: diffMonths })
  }
  if (diffYears < 2) return t('1 year ago')

  // Over 2 years, show specific date
  return formatDateTimeObject(pubDate)
}

/**
 * Announcement status dot indicator
 */
function AnnouncementDot({ type }: { type?: string }) {
  return (
    <span
      className={cn(
        'mt-1.5 inline-block size-2 shrink-0 rounded-full',
        getAnnouncementColorClass(type)
      )}
    />
  )
}

<<<<<<< HEAD
function getTimelineCategory(item: AnnouncementItem): TimelineItem['category'] {
  const source = `${item.type ?? ''} ${item.content ?? ''} ${item.extra ?? ''}`
    .toLowerCase()
    .trim()

  if (source.includes('model') || source.includes('模型')) return 'model'
  if (source.includes('group') || source.includes('分组')) return 'group'
  return 'notice'
}

function getCategoryLabel(
  category: NotificationCategory,
  t: TFunction
): string {
  if (category === 'model') return t('Model')
  if (category === 'group') return t('Group')
  return t('Notice')
=======
function getAnnouncementRenderKey(announcement: AnnouncementItem): string {
  if (announcement.id !== undefined && announcement.id !== null) {
    return `id:${announcement.id}`
  }

  return JSON.stringify({
    content: announcement.content ?? '',
    extra: announcement.extra ?? '',
    publishDate: announcement.publishDate ?? '',
    type: announcement.type ?? '',
  })
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
}

/**
 * Empty state component
 */
function EmptyState({
  icon,
  title,
  description,
}: {
  icon: ReactNode
  title: string
  description?: string
}) {
  return (
    <Empty className='min-h-80 border-0 p-4'>
      <EmptyHeader>
        <EmptyMedia variant='icon'>{icon}</EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        {description ? (
          <EmptyDescription>{description}</EmptyDescription>
        ) : null}
      </EmptyHeader>
    </Empty>
  )
}

/**
 * Notice tab content
 */
function NotificationNotice({
  notice,
  loading,
  t,
}: {
  notice: string
  loading: boolean
  t: TFunction
}) {
  if (loading) {
    return (
      <EmptyState
        icon={<Bell />}
        title={t('Loading...')}
        description={t('Latest platform updates and notices')}
      />
    )
  }

  if (!notice) {
    return <EmptyState icon={<Bell />} title={t('No notice available')} />
  }

  return (
<<<<<<< HEAD
    <ScrollArea className='h-full pr-4'>
      <div className='text-foreground text-base leading-6 [&_p:first-child]:mt-0 [&_p:last-child]:mb-0'>
        <Markdown>{notice}</Markdown>
      </div>
=======
    <ScrollArea className='h-[min(52vh,28rem)] pr-3'>
      <RichContent breaks content={notice} />
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
    </ScrollArea>
  )
}

/**
 * Timeline tab content
 */
function NotificationTimeline({
  items,
  loading,
  t,
}: {
  items: TimelineItem[]
  loading: boolean
  t: TFunction
}) {
  if (loading) {
    return (
      <EmptyState
        icon={<Bell />}
        title={t('Loading...')}
        description={t('Latest platform updates and notices')}
      />
    )
  }

  if (items.length === 0) {
    return (
      <EmptyState icon={<Megaphone />} title={t('No system announcements')} />
    )
  }

  return (
<<<<<<< HEAD
    <ScrollArea className='h-full pr-4'>
      <div className='relative pl-8'>
        <span
          className='bg-border absolute top-3 bottom-3 left-[0.56rem] w-px'
          aria-hidden='true'
        />
        {items.map((item, idx) => {
=======
    <ScrollArea className='h-[min(52vh,28rem)] pr-3'>
      <div className='flex flex-col'>
        {announcements.map((item, idx) => {
          const announcementKey = getAnnouncementRenderKey(item)
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
          const publishDate = item.publishDate
            ? new Date(item.publishDate)
            : null
          const relativeTime = publishDate
            ? getRelativeTime(publishDate, t)
            : ''
          const absoluteTime = publishDate
            ? formatDateTimeObject(publishDate)
            : ''

          return (
<<<<<<< HEAD
            <article
              key={item.key}
              className={cn('relative pb-7 last:pb-0', idx === 0 && 'pt-1')}
            >
              <span className='bg-popover absolute top-2 -left-[1.93rem] z-10 rounded-full p-1'>
                <AnnouncementDot type={item.type} />
              </span>

              <div className='flex min-w-0 flex-col gap-3'>
                <div className='prose-headings:mb-2 prose-headings:text-base prose-headings:font-semibold prose-p:my-2 prose-p:leading-6 prose-strong:font-semibold max-w-none text-base leading-6 [&_p:first-child]:mt-0 [&_p:last-child]:mb-0'>
                  <Markdown>{item.content}</Markdown>
                </div>

                {item.extra ? (
                  <div className='text-muted-foreground max-w-none text-sm leading-6 [&_p:first-child]:mt-0 [&_p:last-child]:mb-0'>
                    <Markdown>{item.extra}</Markdown>
=======
            <div key={announcementKey}>
              <div className='py-3'>
                <div className='flex items-start gap-3'>
                  <AnnouncementDot type={item.type} />
                  <div className='flex min-w-0 flex-1 flex-col gap-2'>
                    <div className='text-sm'>
                      <RichContent breaks content={item.content || ''} />
                    </div>

                    {item.extra ? (
                      <div className='text-muted-foreground text-xs'>
                        <RichContent breaks content={item.extra} />
                      </div>
                    ) : null}

                    {absoluteTime ? (
                      <div className='text-muted-foreground text-xs'>
                        {relativeTime ? `${relativeTime} • ` : null}
                        {absoluteTime}
                      </div>
                    ) : null}
>>>>>>> 43591fba77627cf71f40bcf8e520491fe6ca5c5e
                  </div>
                ) : null}

                <div className='text-muted-foreground flex flex-wrap items-center gap-2 text-sm'>
                  {relativeTime ? <span>{relativeTime}</span> : null}
                  {relativeTime && absoluteTime ? <span>•</span> : null}
                  {absoluteTime ? <span>{absoluteTime}</span> : null}
                  <Badge
                    variant='secondary'
                    className='bg-primary/10 text-primary h-5 rounded-md px-1.5 text-xs'
                  >
                    {getCategoryLabel(item.category, t)}
                  </Badge>
                </div>
              </div>
            </article>
          )
        })}
      </div>
    </ScrollArea>
  )
}

/**
 * Notification popover with Notice and Announcements tabs
 */
export function NotificationPopover({
  open,
  onOpenChange,
  unreadCount,
  activeTab,
  onTabChange,
  notice,
  announcements,
  loading,
  className,
}: NotificationPopoverProps) {
  const { t } = useTranslation()

  const timelineItems = useMemo<TimelineItem[]>(() => {
    return announcements
      .map((item, idx) => ({
        key: String(item.id ?? `${item.publishDate ?? 'announcement'}-${idx}`),
        category: getTimelineCategory(item),
        type: item.type,
        content: item.content || '',
        extra: item.extra,
        publishDate: item.publishDate,
        unread: idx < unreadCount,
      }))
      .filter((item) => item.content.trim())
  }, [announcements, unreadCount])

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogTrigger
        render={
          <Button
            variant='ghost'
            size='icon'
            className={cn('relative size-9', className)}
            aria-label={t('Notifications')}
            onClick={() => onTabChange('notice')}
          />
        }
      >
        <Bell className='size-[1.2rem]' />
        {unreadCount > 0 ? (
          <Badge
            variant='destructive'
            className='absolute -top-1 -right-1 flex h-5 min-w-5 items-center justify-center px-1 text-[10px] font-semibold tabular-nums'
          >
            {unreadCount > 99 ? '99+' : unreadCount}
          </Badge>
        ) : null}
      </DialogTrigger>

      <DialogContent
        showCloseButton={false}
        className='max-h-[calc(100vh-2rem)] !w-[min(45rem,calc(100vw-3rem))] !max-w-none gap-0 overflow-hidden !rounded-[10px] p-0 ring-1 sm:!max-w-none'
      >
        <div className='bg-popover flex h-[min(42rem,calc(100vh-2rem))] flex-col'>
          <div className='flex items-start justify-between gap-4 px-4 pt-4 pb-3'>
            <div className='min-w-0'>
              <DialogTitle className='text-lg font-semibold whitespace-nowrap'>
                {t('System Announcements')}
              </DialogTitle>
              <p className='sr-only'>
                {t('Latest platform updates and notices')}
              </p>
            </div>

            <Button
              variant='ghost'
              size='icon'
              className='size-8 rounded-full'
              onClick={() => onOpenChange(false)}
              aria-label={t('Close')}
            >
              <X className='size-4' />
            </Button>
          </div>

          <Tabs
            value={activeTab}
            onValueChange={(value) =>
              onTabChange(value as 'notice' | 'announcements')
            }
            className='flex min-h-0 flex-1 flex-col gap-0 px-4'
          >
            <TabsList className='bg-muted/70 grid !h-9 w-full grid-cols-2 rounded-lg p-0.5'>
              <TabsTrigger
                value='notice'
                className='!h-full gap-2 rounded-md text-base font-semibold'
              >
                <Bell className='size-4' />
                {t('Notice')}
              </TabsTrigger>
              <TabsTrigger
                value='announcements'
                className='!h-full gap-2 rounded-md text-base font-semibold'
              >
                <Megaphone className='size-4' />
                {t('Timeline')}
              </TabsTrigger>
            </TabsList>

            <TabsContent value='notice' className='min-h-0 flex-1 pt-7'>
              <NotificationNotice notice={notice} loading={loading} t={t} />
            </TabsContent>

            <TabsContent value='announcements' className='min-h-0 flex-1 pt-6'>
              <NotificationTimeline
                items={timelineItems}
                loading={loading}
                t={t}
              />
            </TabsContent>
          </Tabs>

          <div className='border-border/80 flex justify-end gap-3 border-t px-4 py-3'>
            <Button
              variant='secondary'
              className='h-9 rounded-lg px-4 text-base font-semibold'
              onClick={() => onOpenChange(false)}
            >
              {t('Close for today')}
            </Button>
            <Button
              className='h-9 rounded-lg px-4 text-base font-semibold'
              onClick={() => onOpenChange(false)}
            >
              {t('Close')}
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  )
}
