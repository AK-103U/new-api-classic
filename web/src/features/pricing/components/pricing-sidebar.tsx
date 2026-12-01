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
import { memo, useId, useMemo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import {
  ENDPOINT_TYPES,
  FILTER_ALL,
  QUOTA_TYPES,
  getEndpointTypeLabels,
  getQuotaTypeLabels,
} from '../constants'
import { getPricingFacetCounts } from '../lib/filters'
import {
  resolveGroupBadgeIcon,
  resolveGroupIconKey,
} from '../lib/group-display'
import type {
  GroupBadgeConfig,
  GroupDisplayConfig,
  PricingModel,
  PricingVendor,
} from '../types'
import { GroupIcon } from './group-icon'

type FilterOption = {
  value: string
  label: string
  count?: number
  suffix?: string
  icon?: ReactNode
  badge?: GroupBadgeConfig
}

type FilterSectionProps = {
  id: string
  title: string
  value: string
  options: FilterOption[]
  onChange: (value: string) => void
}

export interface PricingSidebarProps {
  quotaTypeFilter: string
  endpointTypeFilter: string
  vendorFilter: string
  groupFilter: string
  onQuotaTypeChange: (value: string) => void
  onEndpointTypeChange: (value: string) => void
  onVendorChange: (value: string) => void
  onGroupChange: (value: string) => void
  vendors: PricingVendor[]
  groups: string[]
  groupRatios?: Record<string, number>
  groupDisplay?: Record<string, GroupDisplayConfig>
  models: PricingModel[]
  className?: string
}

function formatGroupRatio(ratio: number | undefined): string | undefined {
  if (ratio == null) return undefined
  const formatted = Number.isInteger(ratio)
    ? ratio.toString()
    : ratio.toFixed(3).replace(/0+$/, '').replace(/\.$/, '')
  return `x${formatted}`
}

function ensureSelectedOption(
  options: FilterOption[],
  selectedValue: string,
  allValue: string,
  createFallback: () => FilterOption
): FilterOption[] {
  if (
    selectedValue === allValue ||
    options.some((option) => option.value === selectedValue)
  ) {
    return options
  }
  return [...options, createFallback()]
}

function GroupFilterBadge(props: { badge: GroupBadgeConfig; active: boolean }) {
  const label = props.badge.label.trim()
  if (!label) return null

  const BadgeIcon = resolveGroupBadgeIcon(props.badge.icon)
  const tooltip = props.badge.tooltip?.trim()
  const statusBadge = (
    <StatusBadge
      variant={props.badge.variant ?? 'info'}
      icon={BadgeIcon}
      label={label}
      copyable={false}
      title={tooltip ? undefined : label}
      className={
        props.active
          ? 'bg-primary-foreground/20 text-primary-foreground'
          : undefined
      }
    />
  )

  if (!tooltip) {
    return (
      <span className='inline-flex shrink-0 tabular-nums'>{statusBadge}</span>
    )
  }

  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <span
            className='inline-flex shrink-0 tabular-nums'
            aria-label={tooltip}
          />
        }
      >
        {statusBadge}
      </TooltipTrigger>
      <TooltipContent side='top'>{tooltip}</TooltipContent>
    </Tooltip>
  )
}

function FilterChip(props: {
  option: FilterOption
  active: boolean
  onClick: () => void
}) {
  return (
    <Button
      type='button'
      variant={props.active ? 'default' : 'outline'}
      size='sm'
      onClick={props.onClick}
      aria-pressed={props.active}
      className='h-auto max-w-full gap-1.5 rounded-full px-3 py-1 text-xs'
      title={props.option.label}
    >
      {props.option.icon && (
        <span className='shrink-0'>{props.option.icon}</span>
      )}
      <span className='min-w-0 truncate'>{props.option.label}</span>
      {(props.option.suffix || props.option.count != null) && (
        <span
          className={cn(
            'shrink-0 rounded-full px-1.5 py-0.5 text-[12px]',
            props.active
              ? 'bg-primary-foreground/20 text-primary-foreground'
              : 'bg-muted text-muted-foreground'
          )}
        >
          {props.option.suffix ?? props.option.count}
        </span>
      )}
      {props.option.badge && (
        <GroupFilterBadge badge={props.option.badge} active={props.active} />
      )}
    </Button>
  )
}

function FilterSection(props: FilterSectionProps) {
  return (
    <div
      role='group'
      aria-labelledby={props.id}
      className='flex flex-col gap-1.5 sm:col-span-2 sm:grid sm:grid-cols-subgrid sm:items-start'
    >
      <span
        id={props.id}
        className='text-muted-foreground text-sm whitespace-nowrap sm:pt-1.5'
      >
        {props.title}
      </span>
      <div className='flex flex-wrap gap-2'>
        {props.options.map((option) => (
          <FilterChip
            key={option.value}
            option={option}
            active={props.value === option.value}
            onClick={() => props.onChange(option.value)}
          />
        ))}
      </div>
    </div>
  )
}

export const PricingSidebar = memo(function PricingSidebar(
  props: PricingSidebarProps
) {
  const { t } = useTranslation()
  const idPrefix = useId()
  const counts = useMemo(
    () =>
      getPricingFacetCounts(props.models, {
        vendor: props.vendorFilter,
        group: props.groupFilter,
        quotaType: props.quotaTypeFilter,
        endpointType: props.endpointTypeFilter,
      }),
    [
      props.models,
      props.vendorFilter,
      props.groupFilter,
      props.quotaTypeFilter,
      props.endpointTypeFilter,
    ]
  )
  const quotaTypeLabels = getQuotaTypeLabels(t)
  const endpointTypeLabels = getEndpointTypeLabels(t)

  const vendorOptions = ensureSelectedOption(
    [
      {
        value: FILTER_ALL,
        label: t('All'),
        count: counts.platformTotal,
      },
      ...props.vendors
        .map((vendor) => ({
          value: vendor.name,
          label: vendor.name,
          count: counts.vendors.get(vendor.name) ?? 0,
          icon: vendor.icon ? getLobeIcon(vendor.icon, 14) : undefined,
        }))
        .filter(
          (vendor) => vendor.count > 0 || vendor.value === props.vendorFilter
        ),
    ],
    props.vendorFilter,
    FILTER_ALL,
    () => ({
      value: props.vendorFilter,
      label: props.vendorFilter,
      count: counts.vendors.get(props.vendorFilter) ?? 0,
    })
  )

  const buildGroupOption = (group: string): FilterOption => {
    const displayConfig = props.groupDisplay?.[group]
    const iconKey = resolveGroupIconKey(group, displayConfig)
    const badge = displayConfig?.badge?.label?.trim()
      ? displayConfig.badge
      : undefined
    return {
      value: group,
      label: group,
      suffix: formatGroupRatio(props.groupRatios?.[group]),
      icon: iconKey ? <GroupIcon iconKey={iconKey} size={14} /> : undefined,
      badge,
    }
  }

  const groupOptions = ensureSelectedOption(
    [
      {
        value: FILTER_ALL,
        label: t('All'),
      },
      ...props.groups
        .filter(
          (group) =>
            (counts.groups.get(group) ?? 0) > 0 || group === props.groupFilter
        )
        .map(buildGroupOption),
    ],
    props.groupFilter,
    FILTER_ALL,
    () => buildGroupOption(props.groupFilter)
  )

  const quotaOptions: FilterOption[] = [
    {
      value: QUOTA_TYPES.ALL,
      label: t('All'),
      count: counts.quotaTotal,
    },
    ...[QUOTA_TYPES.TOKEN, QUOTA_TYPES.REQUEST, QUOTA_TYPES.TASK]
      .map((value) => ({
        value,
        label: quotaTypeLabels[value],
        count: counts.quotas[value],
      }))
      .filter(
        (option) => option.count > 0 || option.value === props.quotaTypeFilter
      ),
  ]

  const endpointOptions = ensureSelectedOption(
    [
      {
        value: ENDPOINT_TYPES.ALL,
        label: t('All'),
        count: counts.endpointTotal,
      },
      ...Object.entries(endpointTypeLabels)
        .filter(([value]) => value !== ENDPOINT_TYPES.ALL)
        .map(([value, label]) => ({
          value,
          label,
          count: counts.endpoints.get(value) ?? 0,
        }))
        .filter(
          (option) =>
            option.count > 0 || option.value === props.endpointTypeFilter
        ),
    ],
    props.endpointTypeFilter,
    ENDPOINT_TYPES.ALL,
    () => ({
      value: props.endpointTypeFilter,
      label: props.endpointTypeFilter,
      count: counts.endpoints.get(props.endpointTypeFilter) ?? 0,
    })
  )

  return (
    <TooltipProvider delay={150}>
      <section
        aria-label={t('Filter')}
        className={cn('bg-card rounded-xl border p-3 sm:p-4', props.className)}
      >
        <div className='flex flex-col gap-3 sm:grid sm:grid-cols-[max-content_minmax(0,1fr)] sm:items-start sm:gap-x-4 sm:gap-y-3'>
          <FilterSection
            id={`${idPrefix}-platform`}
            title={t('Platform')}
            value={props.vendorFilter}
            options={vendorOptions}
            onChange={props.onVendorChange}
          />
          <FilterSection
            id={`${idPrefix}-group`}
            title={t('Groups')}
            value={props.groupFilter}
            options={groupOptions}
            onChange={props.onGroupChange}
          />
          <FilterSection
            id={`${idPrefix}-quota`}
            title={t('Pricing Type')}
            value={props.quotaTypeFilter}
            options={quotaOptions}
            onChange={props.onQuotaTypeChange}
          />
          <FilterSection
            id={`${idPrefix}-endpoint`}
            title={t('Endpoint Type')}
            value={props.endpointTypeFilter}
            options={endpointOptions}
            onChange={props.onEndpointTypeChange}
          />
        </div>
      </section>
    </TooltipProvider>
  )
})
