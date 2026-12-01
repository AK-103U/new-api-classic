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
import { useEffect, useState } from 'react'

import { getLobeIcon, hasLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import {
  getCachedCustomGroupIconSrc,
  groupIconUrl,
  hasCachedCustomGroupIconSrc,
  loadCustomGroupIcon,
  parseCustomGroupIconRef,
} from '../lib/group-display'

function CustomGroupIconImage(props: {
  customKey: string
  size: number
  className?: string
}) {
  const url = groupIconUrl(props.customKey)
  const [src, setSrc] = useState<string | null>(() =>
    hasCachedCustomGroupIconSrc(url) ? getCachedCustomGroupIconSrc(url) : null
  )
  const [failedUrl, setFailedUrl] = useState<string | null>(null)

  useEffect(() => {
    if (hasCachedCustomGroupIconSrc(url)) {
      setSrc(getCachedCustomGroupIconSrc(url))
      return
    }
    let active = true
    void loadCustomGroupIcon(url).then((loaded) => {
      if (active) setSrc(loaded)
    })
    return () => {
      active = false
    }
  }, [url])

  if (!src || failedUrl === url) {
    return null
  }

  return (
    <img
      src={src}
      alt=''
      aria-hidden='true'
      width={props.size}
      height={props.size}
      onError={() => setFailedUrl(url)}
      className={cn(
        'inline-block shrink-0 rounded-xs object-contain',
        props.className
      )}
      style={{ width: props.size, height: props.size }}
    />
  )
}

export function GroupIcon(props: {
  iconKey: string
  size?: number
  className?: string
}) {
  const size = props.size ?? 14
  const customKey = parseCustomGroupIconRef(props.iconKey)
  if (customKey) {
    return (
      <CustomGroupIconImage
        customKey={customKey}
        size={size}
        className={props.className}
      />
    )
  }
  if (!hasLobeIcon(props.iconKey)) {
    return null
  }
  return <>{getLobeIcon(props.iconKey, size)}</>
}
