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
import { Trash2, Upload } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import {
  sideDrawerContentClassName,
  sideDrawerFooterClassName,
  sideDrawerFormClassName,
  sideDrawerHeaderClassName,
} from '@/components/drawer-layout'
import { StatusBadge, type StatusVariant } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { Combobox } from '@/components/ui/combobox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { GroupIcon } from '@/features/pricing/components/group-icon'
import {
  GROUP_BADGE_ICON_OPTIONS,
  GROUP_BADGE_VARIANT_OPTIONS,
  GROUP_ICON_NONE,
  GroupIconFileError,
  MAX_GROUP_BADGE_LABEL_LENGTH,
  MAX_GROUP_BADGE_TOOLTIP_LENGTH,
  encodeGroupIconFile,
  inferGroupIconKey,
  parseCustomGroupIconRef,
  resolveGroupBadgeIcon,
  resolveGroupIconKey,
  sanitizeGroupDisplayConfig,
} from '@/features/pricing/lib/group-display'
import type { GroupDisplayConfig } from '@/features/pricing/types'
import { handleServerError } from '@/lib/handle-server-error'
import { getLobeIcon, getLobeIconNames, hasLobeIcon } from '@/lib/lobe-icon'
import { requireServerSuccess } from '@/lib/server-error-message'
import { cn } from '@/lib/utils'

import { deleteGroupIcon, listGroupIcons, uploadGroupIcon } from '../api'
import type { GroupIconItem } from '../types'

type IconMode = 'auto' | 'custom' | 'upload' | 'none'

type GroupDisplaySheetProps = {
  target: {
    id: string
    name: string
    ratio: string
    config?: GroupDisplayConfig
  } | null
  onOpenChange: (open: boolean) => void
  onApply: (id: string, next: GroupDisplayConfig | undefined) => void
}

function getInitialIconMode(icon?: string): IconMode {
  const trimmed = icon?.trim()
  if (!trimmed) return 'auto'
  if (trimmed.toLowerCase() === GROUP_ICON_NONE) return 'none'
  if (parseCustomGroupIconRef(trimmed)) return 'upload'
  return 'custom'
}

function formatRatioPreview(ratio: string): string {
  const num = Number(ratio)
  if (!Number.isFinite(num)) return ''
  const formatted = Number.isInteger(num)
    ? num.toString()
    : num.toFixed(3).replace(/0+$/, '').replace(/\.$/, '')
  return `x${formatted}`
}

export function GroupDisplaySheet(props: GroupDisplaySheetProps) {
  const { t } = useTranslation()
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [iconMode, setIconMode] = useState<IconMode>('auto')
  const [lobeIcon, setLobeIcon] = useState('')
  const [uploadedIconKey, setUploadedIconKey] = useState('')
  const [uploadedIcons, setUploadedIcons] = useState<GroupIconItem[]>([])
  const [loadingIcons, setLoadingIcons] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [badgeLabel, setBadgeLabel] = useState('')
  const [badgeVariant, setBadgeVariant] = useState<StatusVariant>('info')
  const [badgeIcon, setBadgeIcon] = useState('sparkles')
  const [badgeTooltip, setBadgeTooltip] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    if (!props.target) return
    const cfg = props.target.config
    const mode = getInitialIconMode(cfg?.icon)
    setIconMode(mode)
    setLobeIcon(mode === 'custom' ? (cfg?.icon ?? '') : '')
    setUploadedIconKey(mode === 'upload' ? (cfg?.icon ?? '') : '')
    setBadgeLabel(cfg?.badge?.label ?? '')
    setBadgeVariant(cfg?.badge?.variant ?? 'info')
    setBadgeIcon(cfg?.badge?.icon ?? (cfg?.badge ? 'none' : 'sparkles'))
    setBadgeTooltip(cfg?.badge?.tooltip ?? '')
    setError('')
  }, [props.target])

  useEffect(() => {
    if (!props.target || iconMode !== 'upload') return
    let active = true
    setLoadingIcons(true)
    void listGroupIcons()
      .then((res) => {
        if (!active) return
        if (res.success && Array.isArray(res.data)) {
          setUploadedIcons(res.data)
        }
      })
      .catch(() => {
        // Non-blocking in isolated fixtures or offline environments.
      })
      .finally(() => {
        if (active) setLoadingIcons(false)
      })
    return () => {
      active = false
    }
  }, [props.target, iconMode])

  const iconOptions = useMemo(() => {
    const names = getLobeIconNames()
    const baseOptions = names.map((name) => ({
      value: name,
      label: name,
      icon: getLobeIcon(name, 18),
    }))
    const trimmedCustom = lobeIcon.trim()
    if (trimmedCustom && !names.includes(trimmedCustom)) {
      return [
        {
          value: trimmedCustom,
          label: trimmedCustom,
          icon: hasLobeIcon(trimmedCustom)
            ? getLobeIcon(trimmedCustom, 18)
            : undefined,
        },
        ...baseOptions,
      ]
    }
    return baseOptions
  }, [lobeIcon])

  const variantItems = useMemo(
    () =>
      GROUP_BADGE_VARIANT_OPTIONS.map((item) => ({
        value: item.value,
        label: t(item.labelKey),
      })),
    [t]
  )

  const badgeIconItems = useMemo(
    () =>
      GROUP_BADGE_ICON_OPTIONS.map((item) => ({
        value: item.value,
        label: t(item.labelKey),
      })),
    [t]
  )

  const draftConfig = useMemo<GroupDisplayConfig | undefined>(() => {
    let icon: string | undefined
    if (iconMode === 'none') {
      icon = GROUP_ICON_NONE
    } else if (iconMode === 'custom') {
      icon = lobeIcon.trim() || undefined
    } else if (iconMode === 'upload') {
      icon = uploadedIconKey.trim() || undefined
    }
    const label = badgeLabel.trim()
    return sanitizeGroupDisplayConfig({
      icon,
      badge: label
        ? {
            label,
            variant: badgeVariant,
            icon: badgeIcon === GROUP_ICON_NONE ? undefined : badgeIcon,
            tooltip: badgeTooltip.trim() || undefined,
          }
        : undefined,
    })
  }, [
    iconMode,
    lobeIcon,
    uploadedIconKey,
    badgeLabel,
    badgeVariant,
    badgeIcon,
    badgeTooltip,
  ])

  const groupName = props.target?.name || 'group'
  const autoIconKey = inferGroupIconKey(groupName)
  const previewIconKey = resolveGroupIconKey(groupName, draftConfig)
  const PreviewBadgeIcon = resolveGroupBadgeIcon(draftConfig?.badge?.icon)
  const ratioPreview = props.target
    ? formatRatioPreview(props.target.ratio)
    : ''

  const handleUploadFile = async (file: File | undefined) => {
    if (!file) return
    setError('')
    setUploading(true)
    try {
      const dataUri = await encodeGroupIconFile(file)
      const baseName = file.name.replace(/\.[^.]+$/, '') || file.name
      const response = requireServerSuccess(
        await uploadGroupIcon(baseName, dataUri)
      )
      const item = response.data
      if (item) {
        setUploadedIconKey(item.icon_key)
        setUploadedIcons((prev) => [
          item,
          ...prev.filter((existing) => existing.key !== item.key),
        ])
        toast.success(t('Icon uploaded'))
      }
    } catch (err) {
      if (err instanceof GroupIconFileError) {
        setError(
          err.reason === 'too_large'
            ? t('Icon file must not exceed 256 KiB.')
            : t('Only SVG, PNG, and WebP icons are supported.')
        )
      } else {
        handleServerError(err, t('Failed to upload icon'))
      }
    } finally {
      setUploading(false)
    }
  }

  const handleDeleteUploadedIcon = async (item: GroupIconItem) => {
    try {
      requireServerSuccess(await deleteGroupIcon(item.key))
      setUploadedIcons((prev) =>
        prev.filter((existing) => existing.key !== item.key)
      )
      if (uploadedIconKey === item.icon_key) {
        setUploadedIconKey('')
      }
      toast.success(t('Icon deleted'))
    } catch (err) {
      handleServerError(err, t('Failed to delete icon'))
    }
  }

  const handleApply = () => {
    if (!props.target) return
    if (iconMode === 'custom' && !lobeIcon.trim()) {
      setError(t('Select an icon or switch to Auto or No icon.'))
      return
    }
    if (iconMode === 'upload' && !uploadedIconKey.trim()) {
      setError(t('Upload an icon or pick an uploaded icon.'))
      return
    }
    if (badgeTooltip.trim() && !badgeLabel.trim()) {
      setError(t('Enter a badge label before setting a tooltip.'))
      return
    }
    props.onApply(props.target.id, draftConfig)
    props.onOpenChange(false)
  }

  const handleClearBadge = () => {
    setBadgeLabel('')
    setBadgeVariant('info')
    setBadgeIcon('sparkles')
    setBadgeTooltip('')
    setError('')
  }

  return (
    <Sheet open={props.target !== null} onOpenChange={props.onOpenChange}>
      <SheetContent
        side='right'
        className={sideDrawerContentClassName('sm:max-w-md')}
      >
        <SheetHeader className={sideDrawerHeaderClassName()}>
          <SheetTitle>
            {t('Group appearance')}
            {props.target?.name ? `: ${props.target.name}` : ''}
          </SheetTitle>
          <SheetDescription>
            {t(
              'Configure the icon and optional status badge shown in the Model Square filter.'
            )}
          </SheetDescription>
        </SheetHeader>

        {props.target && (
          <div className={sideDrawerFormClassName('gap-5')}>
            <div className='bg-muted/30 flex flex-col gap-2 rounded-lg border p-3'>
              <span className='text-muted-foreground text-xs'>
                {t('Preview')}
              </span>
              <div className='flex flex-wrap items-center gap-2'>
                <span className='bg-background inline-flex max-w-full items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium'>
                  {previewIconKey && (
                    <span className='shrink-0'>
                      <GroupIcon iconKey={previewIconKey} size={14} />
                    </span>
                  )}
                  <span className='min-w-0 truncate'>{groupName}</span>
                  {ratioPreview && (
                    <span className='bg-muted text-muted-foreground shrink-0 rounded-full px-1.5 py-0.5 text-[12px]'>
                      {ratioPreview}
                    </span>
                  )}
                  {draftConfig?.badge && (
                    <StatusBadge
                      variant={draftConfig.badge.variant ?? 'info'}
                      icon={PreviewBadgeIcon}
                      label={draftConfig.badge.label}
                      copyable={false}
                      title={draftConfig.badge.tooltip}
                    />
                  )}
                </span>
              </div>
              {draftConfig?.badge?.tooltip && (
                <p className='text-muted-foreground text-xs'>
                  {t('Tooltip')}: {draftConfig.badge.tooltip}
                </p>
              )}
            </div>

            <div className='space-y-3'>
              <Label>{t('Icon')}</Label>
              <div className='flex flex-wrap gap-2'>
                <Button
                  type='button'
                  size='sm'
                  variant={iconMode === 'auto' ? 'secondary' : 'outline'}
                  aria-pressed={iconMode === 'auto'}
                  onClick={() => {
                    setIconMode('auto')
                    setError('')
                  }}
                >
                  {t('Auto')}
                </Button>
                <Button
                  type='button'
                  size='sm'
                  variant={iconMode === 'custom' ? 'secondary' : 'outline'}
                  aria-pressed={iconMode === 'custom'}
                  onClick={() => {
                    setIconMode('custom')
                    setError('')
                  }}
                >
                  {t('Custom')}
                </Button>
                <Button
                  type='button'
                  size='sm'
                  variant={iconMode === 'upload' ? 'secondary' : 'outline'}
                  aria-pressed={iconMode === 'upload'}
                  onClick={() => {
                    setIconMode('upload')
                    setError('')
                  }}
                >
                  {t('Upload')}
                </Button>
                <Button
                  type='button'
                  size='sm'
                  variant={iconMode === 'none' ? 'secondary' : 'outline'}
                  aria-pressed={iconMode === 'none'}
                  onClick={() => {
                    setIconMode('none')
                    setError('')
                  }}
                >
                  {t('No icon')}
                </Button>
              </div>
              {iconMode === 'auto' && (
                <p className='text-muted-foreground text-xs'>
                  {autoIconKey
                    ? t('Auto-matched icon: {{icon}}', { icon: autoIconKey })
                    : t('No brand keyword matched for this group name.')}
                </p>
              )}
              {iconMode === 'custom' && (
                <Combobox
                  options={iconOptions}
                  value={lobeIcon || null}
                  onValueChange={(value) => {
                    setLobeIcon(value ?? '')
                    setError('')
                  }}
                  showSelectedIcon
                  searchPlaceholder={t('Search icons...')}
                  emptyText={t('No matching icons')}
                  aria-label={t('Group icon')}
                  className='w-full'
                />
              )}
              {iconMode === 'upload' && (
                <div className='space-y-3'>
                  <div className='flex flex-wrap items-center gap-2'>
                    <input
                      ref={fileInputRef}
                      type='file'
                      accept='.svg,.png,.webp,image/svg+xml,image/png,image/webp'
                      aria-label={t('Upload icon file')}
                      className='sr-only'
                      onChange={(event) => {
                        void handleUploadFile(event.target.files?.[0])
                        event.target.value = ''
                      }}
                    />
                    <Button
                      type='button'
                      variant='outline'
                      size='sm'
                      disabled={uploading}
                      onClick={() => fileInputRef.current?.click()}
                    >
                      <Upload className='mr-1.5 size-3.5' aria-hidden='true' />
                      {uploading ? t('Uploading...') : t('Upload icon')}
                    </Button>
                    <span className='text-muted-foreground text-xs'>
                      {t('SVG, PNG, or WebP up to 256 KiB.')}
                    </span>
                  </div>

                  <div className='space-y-1.5'>
                    <span className='text-muted-foreground text-xs'>
                      {t('Uploaded icons')}
                    </span>
                    {loadingIcons && (
                      <p className='text-muted-foreground text-xs'>
                        {t('Loading...')}
                      </p>
                    )}
                    {!loadingIcons && uploadedIcons.length === 0 && (
                      <p className='text-muted-foreground text-xs'>
                        {t('No uploaded icons yet.')}
                      </p>
                    )}
                    {!loadingIcons && uploadedIcons.length > 0 && (
                      <div className='flex flex-wrap gap-2'>
                        {uploadedIcons.map((item) => {
                          const selected = uploadedIconKey === item.icon_key
                          return (
                            <div
                              key={item.key}
                              className={cn(
                                'inline-flex items-center gap-1 rounded-full border pr-1 pl-2 text-xs',
                                selected
                                  ? 'border-primary bg-primary/10'
                                  : 'bg-background'
                              )}
                            >
                              <button
                                type='button'
                                onClick={() => {
                                  setUploadedIconKey(item.icon_key)
                                  setError('')
                                }}
                                aria-pressed={selected}
                                className='inline-flex items-center gap-1.5 py-1 pr-1'
                                title={item.name}
                              >
                                <GroupIcon iconKey={item.icon_key} size={14} />
                                <span className='max-w-28 truncate'>
                                  {item.name}
                                </span>
                              </button>
                              <Button
                                type='button'
                                variant='ghost'
                                size='icon-xs'
                                aria-label={t('Delete icon {{name}}', {
                                  name: item.name,
                                })}
                                onClick={() =>
                                  void handleDeleteUploadedIcon(item)
                                }
                              >
                                <Trash2 className='size-3' aria-hidden='true' />
                              </Button>
                            </div>
                          )
                        })}
                      </div>
                    )}
                  </div>
                </div>
              )}
            </div>

            <div className='space-y-3 border-t pt-4'>
              <div className='flex items-center justify-between'>
                <span className='text-sm leading-none font-medium'>
                  {t('Special badge')}
                </span>
                {(badgeLabel || badgeTooltip) && (
                  <Button
                    type='button'
                    variant='ghost'
                    size='sm'
                    onClick={handleClearBadge}
                  >
                    {t('Clear badge')}
                  </Button>
                )}
              </div>

              <div className='grid gap-3 sm:grid-cols-2'>
                <div className='space-y-1.5 sm:col-span-2'>
                  <Label
                    htmlFor='group-badge-label'
                    className='text-muted-foreground text-xs'
                  >
                    {t('Badge text')}
                  </Label>
                  <Input
                    id='group-badge-label'
                    value={badgeLabel}
                    maxLength={MAX_GROUP_BADGE_LABEL_LENGTH}
                    placeholder={t('e.g. New, Hot, Discount')}
                    onChange={(event) => {
                      setBadgeLabel(event.target.value)
                      setError('')
                    }}
                  />
                </div>

                <div className='space-y-1.5'>
                  <Label className='text-muted-foreground text-xs'>
                    {t('Badge style')}
                  </Label>
                  <Select
                    items={variantItems}
                    value={badgeVariant}
                    onValueChange={(value) => {
                      if (value) setBadgeVariant(value as StatusVariant)
                    }}
                  >
                    <SelectTrigger
                      aria-label={t('Badge style')}
                      className='w-full'
                    >
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {variantItems.map((item) => (
                        <SelectItem key={item.value} value={item.value}>
                          {item.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                <div className='space-y-1.5'>
                  <Label className='text-muted-foreground text-xs'>
                    {t('Badge icon')}
                  </Label>
                  <Select
                    items={badgeIconItems}
                    value={badgeIcon}
                    onValueChange={(value) => {
                      if (value) setBadgeIcon(value)
                    }}
                  >
                    <SelectTrigger
                      aria-label={t('Badge icon')}
                      className='w-full'
                    >
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {GROUP_BADGE_ICON_OPTIONS.map((item) => {
                        const ItemIcon = item.icon
                        return (
                          <SelectItem key={item.value} value={item.value}>
                            {ItemIcon && (
                              <ItemIcon
                                className='size-3.5 shrink-0'
                                aria-hidden='true'
                              />
                            )}
                            <span>{t(item.labelKey)}</span>
                          </SelectItem>
                        )
                      })}
                    </SelectContent>
                  </Select>
                </div>

                <div className='space-y-1.5 sm:col-span-2'>
                  <Label
                    htmlFor='group-badge-tooltip'
                    className='text-muted-foreground text-xs'
                  >
                    {t('Hover tooltip')}
                  </Label>
                  <Input
                    id='group-badge-tooltip'
                    value={badgeTooltip}
                    maxLength={MAX_GROUP_BADGE_TOOLTIP_LENGTH}
                    placeholder={t('Optional explanation shown on hover')}
                    onChange={(event) => {
                      setBadgeTooltip(event.target.value)
                      setError('')
                    }}
                  />
                </div>
              </div>
            </div>

            {error && <p className='text-destructive text-sm'>{error}</p>}
          </div>
        )}

        <SheetFooter className={sideDrawerFooterClassName()}>
          <Button
            type='button'
            variant='outline'
            onClick={() => props.onOpenChange(false)}
          >
            {t('Cancel')}
          </Button>
          <Button type='button' onClick={handleApply}>
            {t('Apply')}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
