import { WEIGHT_CATEGORIES, type AgeCategory, type Gender } from '../data/categories'

export function weightCategoryNumber(age: AgeCategory | undefined, gender: Gender | undefined, category: string): number | null {
  if (!age || !gender) return null
  const index = WEIGHT_CATEGORIES[age]?.[gender]?.indexOf(category) ?? -1
  return index < 0 ? null : index + 1
}

export function weightCategoryLabel(age: AgeCategory | undefined, gender: Gender | undefined, category: string): string {
  const number = weightCategoryNumber(age, gender, category)
  return number === null
    ? `وزن ${category}`
    : `وزن ${number.toLocaleString('fa-IR')} (${category} کیلوگرم)`
}
