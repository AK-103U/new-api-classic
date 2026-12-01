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
import {
  Flame,
  Percent,
  ShieldCheck,
  Sparkles,
  Star,
  Tag,
  Zap,
  type LucideIcon,
} from 'lucide-react'

import type { StatusVariant } from '@/components/status-badge'
import { api } from '@/lib/api'
import { hasLobeIcon } from '@/lib/lobe-icon'

import type { GroupBadgeConfig, GroupDisplayConfig } from '../types'

export const GROUP_ICON_NONE = 'none'
export const CUSTOM_GROUP_ICON_PREFIX = 'custom:'
export const MAX_CUSTOM_GROUP_ICON_BYTES = 256 * 1024
export const MAX_GROUP_ICON_LENGTH = 120
export const MAX_GROUP_BADGE_LABEL_LENGTH = 24
export const MAX_GROUP_BADGE_TOOLTIP_LENGTH = 200

export const GROUP_BADGE_VARIANT_OPTIONS: readonly {
  value: StatusVariant
  labelKey: string
}[] = [
  { value: 'info', labelKey: 'Info' },
  { value: 'success', labelKey: 'Success' },
  { value: 'warning', labelKey: 'Warning' },
  { value: 'danger', labelKey: 'Danger' },
  { value: 'purple', labelKey: 'Purple' },
  { value: 'neutral', labelKey: 'Neutral' },
] as const

export const ALLOWED_GROUP_BADGE_VARIANTS = new Set<string>([
  'success',
  'warning',
  'danger',
  'info',
  'neutral',
  'purple',
  'amber',
  'blue',
  'cyan',
  'green',
  'grey',
  'indigo',
  'light-blue',
  'light-green',
  'lime',
  'orange',
  'pink',
  'red',
  'teal',
  'violet',
  'yellow',
])

export const GROUP_BADGE_ICON_MAP = {
  sparkles: Sparkles,
  flame: Flame,
  tag: Tag,
  percent: Percent,
  star: Star,
  zap: Zap,
  'shield-check': ShieldCheck,
} as const satisfies Record<string, LucideIcon>

export type GroupBadgeIconKey = keyof typeof GROUP_BADGE_ICON_MAP

export const GROUP_BADGE_ICON_OPTIONS: readonly {
  value: string
  labelKey: string
  icon?: LucideIcon
}[] = [
  { value: 'none', labelKey: 'No icon' },
  { value: 'sparkles', labelKey: 'Sparkles', icon: Sparkles },
  { value: 'flame', labelKey: 'Flame', icon: Flame },
  { value: 'tag', labelKey: 'Tag', icon: Tag },
  { value: 'percent', labelKey: 'Discount', icon: Percent },
  { value: 'star', labelKey: 'Featured', icon: Star },
  { value: 'zap', labelKey: 'Fast', icon: Zap },
  { value: 'shield-check', labelKey: 'Official', icon: ShieldCheck },
] as const

// Order matters: match specific model families before cloud hosting prefixes
// (e.g. "Azure-GPT" -> OpenAI, "AWS_Quick claude" -> Claude, "Azure-福利" -> Azure).
const GROUP_ICON_RULES: readonly [RegExp, string][] = [
  [/claude|anthropic/i, 'Claude.Color'],
  [/(?:^|[^a-z])(?:chatgpt|openai|gpt)/i, 'OpenAI'],
  [/gemini/i, 'Gemini.Color'],
  [/deepseek/i, 'DeepSeek.Color'],
  [/grok|(?:^|[^a-z])xai(?:$|[^a-z])/i, 'Grok'],
  [/(?:^|[^a-z])(?:chatglm|glm|zhipu)/i, 'Zhipu.Color'],
  [/(?:^|[^a-z])(?:kimi|moonshot)/i, 'Moonshot'],
  [/(?:^|[^a-z])(?:qwen|tongyi|dashscope)/i, 'Qwen.Color'],
  [/(?:^|[^a-z])(?:doubao|volcengine)/i, 'Doubao.Color'],
  [/(?:^|[^a-z])minimax/i, 'Minimax.Color'],
  [/(?:^|[^a-z])mistral/i, 'Mistral.Color'],
  [/(?:^|[^a-z])cohere/i, 'Cohere.Color'],
  [/(?:^|[^a-z])perplexity/i, 'Perplexity.Color'],
  [/(?:^|[^a-z])vertex/i, 'VertexAI.Color'],
  [/(?:^|[^a-z])bedrock/i, 'Bedrock.Color'],
  [/(?:^|[^a-z])azure/i, 'Azure.Color'],
  [/(?:^|[^a-z])aws(?:$|[^a-z])/i, 'Aws.Color'],
]

export function inferGroupIconKey(groupName: string): string | undefined {
  const trimmed = groupName.trim()
  if (!trimmed) return undefined
  for (const [pattern, iconKey] of GROUP_ICON_RULES) {
    if (pattern.test(trimmed) && hasLobeIcon(iconKey)) {
      return iconKey
    }
  }
  return undefined
}

export function isValidCustomGroupIconKey(key: string): boolean {
  return /^[a-f0-9]{16}$/.test(key)
}

export function parseCustomGroupIconRef(iconKey?: string): string | undefined {
  const trimmed = iconKey?.trim()
  if (!trimmed || !trimmed.startsWith(CUSTOM_GROUP_ICON_PREFIX)) {
    return undefined
  }
  const key = trimmed.slice(CUSTOM_GROUP_ICON_PREFIX.length)
  return isValidCustomGroupIconKey(key) ? key : undefined
}

export function groupIconUrl(key: string): string {
  return `/api/pricing/group-icon/${encodeURIComponent(key)}`
}

export type GroupIconMediaType = 'image/svg+xml' | 'image/png' | 'image/webp'

export function groupIconMediaType(
  fileName: string,
  mimeType?: string
): GroupIconMediaType | null {
  const lower = fileName.toLowerCase()
  if (lower.endsWith('.svg')) return 'image/svg+xml'
  if (lower.endsWith('.png')) return 'image/png'
  if (lower.endsWith('.webp')) return 'image/webp'
  if (
    mimeType === 'image/svg+xml' ||
    mimeType === 'image/png' ||
    mimeType === 'image/webp'
  ) {
    return mimeType
  }
  return null
}

export type GroupIconFileFailure = 'unsupported_type' | 'too_large'

export class GroupIconFileError extends Error {
  constructor(public reason: GroupIconFileFailure) {
    super(reason)
  }
}

function bytesToBase64(bytes: Uint8Array): string {
  let binary = ''
  const chunk = 0x8000
  for (let offset = 0; offset < bytes.length; offset += chunk) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + chunk))
  }
  return btoa(binary)
}

export async function encodeGroupIconFile(file: File): Promise<string> {
  const mediaType = groupIconMediaType(file.name, file.type)
  if (!mediaType) throw new GroupIconFileError('unsupported_type')
  if (file.size > MAX_CUSTOM_GROUP_ICON_BYTES) {
    throw new GroupIconFileError('too_large')
  }
  const bytes = new Uint8Array(await file.arrayBuffer())
  const dataUri = `data:${mediaType};base64,${bytesToBase64(bytes)}`
  if (dataUri.length > MAX_CUSTOM_GROUP_ICON_BYTES) {
    throw new GroupIconFileError('too_large')
  }
  return dataUri
}

export function resolveGroupIconKey(
  groupName: string,
  config?: GroupDisplayConfig
): string | undefined {
  const configured = config?.icon?.trim()
  if (configured?.toLowerCase() === GROUP_ICON_NONE) {
    return undefined
  }
  if (configured?.startsWith(CUSTOM_GROUP_ICON_PREFIX)) {
    const customKey = parseCustomGroupIconRef(configured)
    return customKey ? `${CUSTOM_GROUP_ICON_PREFIX}${customKey}` : undefined
  }
  if (configured) {
    return hasLobeIcon(configured) ? configured : undefined
  }
  return inferGroupIconKey(groupName)
}

export function resolveGroupBadgeIcon(
  iconKey?: string
): LucideIcon | undefined {
  const normalized = iconKey?.trim().toLowerCase()
  if (!normalized || normalized === GROUP_ICON_NONE) return undefined
  if (normalized in GROUP_BADGE_ICON_MAP) {
    return GROUP_BADGE_ICON_MAP[normalized as GroupBadgeIconKey]
  }
  return undefined
}

export function sanitizeGroupDisplayConfig(
  config: GroupDisplayConfig | undefined
): GroupDisplayConfig | undefined {
  if (!config || typeof config !== 'object') return undefined
  const icon = typeof config.icon === 'string' ? config.icon.trim() : ''
  let badge: GroupBadgeConfig | undefined
  if (config.badge && typeof config.badge === 'object') {
    const label =
      typeof config.badge.label === 'string' ? config.badge.label.trim() : ''
    if (label) {
      const variant =
        typeof config.badge.variant === 'string' &&
        ALLOWED_GROUP_BADGE_VARIANTS.has(config.badge.variant.trim())
          ? (config.badge.variant.trim() as StatusVariant)
          : undefined
      const badgeIcon =
        typeof config.badge.icon === 'string' ? config.badge.icon.trim() : ''
      const tooltip =
        typeof config.badge.tooltip === 'string'
          ? config.badge.tooltip.trim()
          : ''
      badge = {
        label,
        ...(variant ? { variant } : {}),
        ...(badgeIcon && badgeIcon !== GROUP_ICON_NONE
          ? { icon: badgeIcon }
          : {}),
        ...(tooltip ? { tooltip } : {}),
      }
    }
  }
  if (!icon && !badge) return undefined
  return {
    ...(icon ? { icon } : {}),
    ...(badge ? { badge } : {}),
  }
}

export function parseGroupDisplayMap(
  raw: string
): Record<string, GroupDisplayConfig> {
  const trimmed = raw.trim()
  if (!trimmed) return {}
  try {
    const parsed = JSON.parse(trimmed) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return {}
    }
    const result: Record<string, GroupDisplayConfig> = {}
    for (const [key, value] of Object.entries(parsed)) {
      const name = key.trim()
      if (!name) continue
      const sanitized = sanitizeGroupDisplayConfig(
        value as GroupDisplayConfig | undefined
      )
      if (sanitized) {
        result[name] = sanitized
      }
    }
    return result
  } catch {
    return {}
  }
}

export function serializeGroupDisplayMap(
  map: Record<string, GroupDisplayConfig>
): string {
  const clean: Record<string, GroupDisplayConfig> = {}
  for (const [key, value] of Object.entries(map)) {
    const name = key.trim()
    if (!name) continue
    const sanitized = sanitizeGroupDisplayConfig(value)
    if (sanitized) {
      clean[name] = sanitized
    }
  }
  return JSON.stringify(clean, null, 2)
}

const resolvedCustomIconSrc = new Map<string, string | null>()
const inFlightIconLoads = new Map<string, Promise<string | null>>()

export function getCachedCustomGroupIconSrc(url: string): string | null {
  return resolvedCustomIconSrc.get(url) ?? null
}

export function hasCachedCustomGroupIconSrc(url: string): boolean {
  return resolvedCustomIconSrc.has(url)
}

export function loadCustomGroupIcon(url: string): Promise<string | null> {
  if (resolvedCustomIconSrc.has(url)) {
    return Promise.resolve(resolvedCustomIconSrc.get(url) ?? null)
  }
  const existing = inFlightIconLoads.get(url)
  if (existing) return existing

  const promise = api
    .get<Blob>(url, {
      responseType: 'blob',
      disableDuplicate: true,
      skipErrorHandler: true,
      skipBusinessError: true,
    })
    .then((response) => {
      const blob = response?.data
      if (
        !blob ||
        typeof blob.type !== 'string' ||
        !blob.type.startsWith('image/') ||
        typeof URL.createObjectURL !== 'function'
      ) {
        return null
      }
      const objectUrl = URL.createObjectURL(blob)
      resolvedCustomIconSrc.set(url, objectUrl)
      return objectUrl
    })
    .catch(() => null)
    .finally(() => {
      inFlightIconLoads.delete(url)
    })

  inFlightIconLoads.set(url, promise)
  return promise
}

export function clearGroupIconCache() {
  for (const src of resolvedCustomIconSrc.values()) {
    if (src && typeof URL.revokeObjectURL === 'function') {
      URL.revokeObjectURL(src)
    }
  }
  resolvedCustomIconSrc.clear()
  inFlightIconLoads.clear()
}
