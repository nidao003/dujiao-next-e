export const storefrontTemplates = ['classic', 'vault', 'atelier'] as const
export type StorefrontTemplate = (typeof storefrontTemplates)[number]

export const parseStorefrontTemplate = (value: unknown): StorefrontTemplate | '' => {
  const name = typeof value === 'string' ? value.trim() : ''
  return storefrontTemplates.find((template) => template === name) ?? ''
}

export const navbarAlignments = ['left', 'center', 'right'] as const
export type NavbarAlignment = (typeof navbarAlignments)[number]

export const parseNavbarAlignment = (value: unknown): NavbarAlignment => {
  const name = typeof value === 'string' ? value.trim() : ''
  return navbarAlignments.find((alignment) => alignment === name) ?? 'center'
}
