import type { Tournament } from '../types'

export function hasSecondDay(tournament: Tournament | null | undefined): boolean {
  return ((tournament as any)?.settings?.schedule?.days?.length ?? 0) > 1
}

export function categoryDay(tournament: Tournament | null | undefined, category: string): number {
  if (!hasSecondDay(tournament)) return 1
  return Number((tournament as any)?.settings?.schedule?.categoryDays?.[category]) === 2 ? 2 : 1
}

export function matchDay(tournament: Tournament | null | undefined, match: { day?: number; weightCategory: string }): number {
  return match.day === 1 || match.day === 2 ? match.day : categoryDay(tournament, match.weightCategory)
}
