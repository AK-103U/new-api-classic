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
import { type ChangeEvent, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'

const MAX_ICON_FILE_SIZE = 100 * 1024

type PaymentIconFieldProps = {
  value: string
  alt: string
  onChange: (icon: string) => void
}

/**
 * Icon picker for a payment option shown in the wallet. The uploaded file is
 * stored inline as a data URL, so the option needs no separate asset hosting.
 */
export function PaymentIconField(props: PaymentIconFieldProps) {
  const { t } = useTranslation()
  const fileInputRef = useRef<HTMLInputElement | null>(null)

  const handleFileChange = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) {
      return
    }
    if (file.size > MAX_ICON_FILE_SIZE) {
      toast.error(t('Icon file must be 100 KB or smaller'))
      return
    }
    const reader = new FileReader()
    reader.addEventListener('load', () => {
      props.onChange(typeof reader.result === 'string' ? reader.result : '')
    })
    reader.readAsDataURL(file)
  }

  return (
    <div className='grid gap-2'>
      <Label>{t('Icon')}</Label>
      <div className='flex items-center gap-3'>
        {props.value ? (
          <img
            src={props.value}
            alt={props.alt}
            className='h-10 w-10 rounded border object-contain p-1'
          />
        ) : (
          <div className='bg-muted text-muted-foreground flex h-10 w-10 items-center justify-center rounded border text-xs'>
            {t('Icon')}
          </div>
        )}
        <input
          ref={fileInputRef}
          type='file'
          accept='image/png,image/jpeg,image/svg+xml,image/webp'
          className='hidden'
          aria-label={t('Upload')}
          onChange={handleFileChange}
        />
        <Button
          type='button'
          variant='outline'
          onClick={() => fileInputRef.current?.click()}
        >
          {t('Upload')}
        </Button>
        {props.value ? (
          <Button
            type='button'
            variant='outline'
            onClick={() => props.onChange('')}
          >
            {t('Clear')}
          </Button>
        ) : null}
      </div>
      <p className='text-muted-foreground text-xs'>
        {t(
          'Supports PNG, JPG, SVG, or WebP. Recommended size: 128×128 or smaller.'
        )}
      </p>
    </div>
  )
}
