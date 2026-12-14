export type StorefrontTemplate = 'classic' | 'vault' | 'atelier'

export const STOREFRONT_TEMPLATES: StorefrontTemplate[] = ['classic', 'vault', 'atelier']

export const isTemplate = (value: unknown): value is StorefrontTemplate =>
    typeof value === 'string' && (STOREFRONT_TEMPLATES as string[]).includes(value)

/** 空值表示跟随当前店面，包括本地预览；指定的样式始终优先。 */
export const resolveNavbarTemplate = (value: unknown, storefront: StorefrontTemplate): StorefrontTemplate =>
    isTemplate(value) ? value : storefront
