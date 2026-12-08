import test from 'node:test'
import './poomsae.test'
import './leagueAthleteExcel.test'
import './publicCompetition.test'
import assert from 'node:assert/strict'
import { createPinia, setActivePinia } from 'pinia'
import { generateBracket, recordResult } from '../src/utils/bracket'
import { checkWeight, emptyWeighIn, recordAttempt, migrateAthleteWeighIn, sign } from '../src/utils/weighIn'
import { emptyRound, resolveMatch } from '../src/utils/scoring'
import { useTournamentStore } from '../src/stores/tournament'
import { useLeagueStore } from '../src/stores/league'
import type { Athlete } from '../src/types'
import { tournamentSeedsForGroup } from '../src/utils/leagueRoster'
import { weightCategoryLabel, weightCategoryNumber } from '../src/utils/weightCategoryLabel'
import { categoryDay, hasSecondDay, matchDay } from '../src/utils/tournamentDays'

const categories = ['-54', '-58', '-63', '-68', '-74', '-80', '-87', '+87']
const athlete = (i: number): Athlete => ({ id: crypto.randomUUID(), name: `Athlete ${i}`, club: `Club ${i}`, weightCategory: '-54', ranking: i })

test('two-day views use saved weight assignments and keep legacy match days compatible', () => {
  const tournament: any = { settings: { schedule: { days: [{ day: 1 }, { day: 2 }], categoryDays: { '-54': 1, '-58': 2 } } } }
  assert.equal(hasSecondDay(tournament), true)
  assert.equal(categoryDay(tournament, '-54'), 1)
  assert.equal(categoryDay(tournament, '-58'), 2)
  assert.equal(matchDay(tournament, { weightCategory: '-58' }), 2)
  assert.equal(matchDay(tournament, { weightCategory: '-58', day: 1 }), 1)
  assert.equal(categoryDay({ settings: { schedule: { days: [{ day: 1 }] } } } as any, '-58'), 1)
})

test('weight numbers stay official across odd and even tournament days', () => {
  assert.equal(weightCategoryNumber('نوجوانان', 'male', '-45'), 1)
  assert.equal(weightCategoryNumber('نوجوانان', 'male', '-48'), 2)
  assert.equal(weightCategoryNumber('نوجوانان', 'male', '-51'), 3)
  assert.equal(weightCategoryNumber('نوجوانان', 'male', '-55'), 4)
  assert.equal(weightCategoryLabel('نوجوانان', 'male', '-55'), 'وزن ۴ (-55 کیلوگرم)')
  assert.equal(checkWeight(45, '-48', ['-45', '-48', '-51', '-55']).ok, false)
  assert.equal(checkWeight(45.1, '-48', ['-45', '-48', '-51', '-55']).ok, true)
})

test('weight boundaries agree with the desktop contract', () => {
  for (const [weight, ok] of [[54, false], [54.001, true], [58, true], [58.2, true], [58.201, false]] as const)
    assert.equal(checkWeight(weight, '-58', categories).ok, ok)
  assert.equal(checkWeight(87, '+87', categories).ok, false)
  assert.equal(checkWeight(87.001, '+87', categories).ok, true)
  assert.equal(checkWeight(58.2, '-58', categories).withTolerance, true)
})
test('league roster, including inherited club group, is the tournament source of truth', () => {
  const league: any = { clubs: [{ id: 'c1', name: 'Club A', groupId: 'g1' }], athletes: [
    { id: 'la1', name: 'Active', clubId: 'c1', club: 'old name', groupId: null, isActive: true, weightCategory: '-54' },
    { id: 'la2', name: 'Inactive', clubId: 'c1', groupId: null, isActive: false, weightCategory: '-58' },
    { id: 'la3', name: 'No weight', clubId: 'c1', groupId: null, isActive: true, weightCategory: null },
  ] }
  assert.deepEqual(tournamentSeedsForGroup(league, 'g1'), [{ sourceLeagueAthleteId: 'la1', name: 'Active', coach: '', club: 'Club A', weightCategory: '-54', ranking: undefined }])
})
test('invalid inputs do not consume weigh-in attempts', () => {
  const initial = emptyWeighIn()
  for (const weight of [NaN, Infinity, -1, 0]) assert.equal(recordAttempt(initial, weight, '-58', categories), initial)
  assert.equal(recordAttempt(initial, 58, '-999', categories), initial)
  const first = recordAttempt(initial, 60, '-58', categories)
  assert.equal(first.status, 'pending')
  const second = recordAttempt(first, 60, '-58', categories)
  assert.equal(second.status, 'failed')
  assert.equal(recordAttempt(second, 58, '-58', categories), second)
})
test('legacy approved weigh-ins survive migration without invented measurements', () => {
  const migrated = migrateAthleteWeighIn({ ...athlete(1), weighedIn: true })
  assert.equal(migrated.weighIn?.status, 'passed')
  assert.equal(migrated.weighIn?.weightKg, null)
  assert.deepEqual(migrated.weighIn?.attempts, [])
  const conflict = migrateAthleteWeighIn({ ...athlete(2), weighedIn: true, weighIn: emptyWeighIn() })
  assert.equal(conflict.weighedIn, false)
})
test('blank signatures do not consume the signature slot', () => {
  const passed = recordAttempt(emptyWeighIn(), 54, '-54', categories)
  assert.equal(sign(passed, '   '), passed)
})
test('seed order, automatic byes and single final shape', () => {
  const athletes = Array.from({ length: 8 }, (_, i) => athlete(i + 1))
  const bracket = generateBracket(athletes, '-54', 1, 'ranked')
  const ranking = new Map(athletes.map(a => [a.id, a.ranking]))
  assert.deepEqual(bracket.filter(m => m.round === 1).flatMap(m => [ranking.get(m.athlete1Id!), ranking.get(m.athlete2Id!)]), [1, 8, 5, 4, 3, 6, 7, 2])
  assert.equal(generateBracket(athletes.slice(0, 2), '-54', 1, 'ranked')[0].side, 'final')
  for (let n = 2; n <= 33; n++) {
    const entries = Array.from({ length: n }, (_, i) => athlete(i + 1))
    const matches = generateBracket(entries, '-54', 1, 'ranked')
    assert.equal(matches.filter(m => !m.isBye).length, n - 1)
    for (const bye of matches.filter(m => m.isBye)) {
      assert.equal(bye.status, 'completed'); assert.equal(bye.court, 0); assert.equal(bye.order, 0); assert.ok(bye.winnerId)
    }
  }
})
test('an unrelated athlete cannot win; completed descendants prevent undo', () => {
  const entries = Array.from({ length: 4 }, (_, i) => athlete(i + 1))
  const matches = generateBracket(entries, '-54', 1, 'ranked')
  assert.equal(recordResult(matches, matches[0].id, 'unrelated'), matches)
  let result = recordResult(matches, matches[0].id, matches[0].athlete1Id!)
  result = recordResult(result, matches[1].id, matches[1].athlete1Id!)
  const final = result.find(m => m.side === 'final')!
  result = recordResult(result, final.id, final.athlete2Id!)
  assert.equal(recordResult(result, matches[0].id, matches[0].athlete1Id!), result)
})
test('rounds beyond the configured maximum cannot decide the match', () => {
  const rounds = Array.from({ length: 5 }, (_, i) => emptyRound(i + 1))
  rounds[3].blue.punch = 1; rounds[4].blue.punch = 1
  assert.equal(resolveMatch(rounds).decided, false)
})

function storeFixture() {
  const values = new Map<string, string>()
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, value: {
    getItem: (key: string) => values.get(key) ?? null, setItem: (key: string, value: string) => values.set(key, value),
  } })
  setActivePinia(createPinia())
  const store = useTournamentStore()
  const tournament = store.createTournament('Test', '2026-10-01', 2, 'male', 'بزرگسالان')
  return { store, tournament }
}

test('a full browser cache does not hide a server-confirmed category draw', () => {
  const { store, tournament } = storeFixture()
  localStorage.setItem('tkd_session', JSON.stringify({ token: 'test', orgId: 'org', userId: 'user' }))
  const before = localStorage.getItem('tkd_tournaments')
  const storage = globalThis.localStorage
  const savedSetItem = storage.setItem
  storage.setItem = (key: string, value: string) => {
    if (key === 'tkd_tournaments') throw new DOMException('Storage quota exceeded', 'QuotaExceededError')
    savedSetItem(key, value)
  }
  try {
    const matches = generateBracket([athlete(1), athlete(2)], '-54', 1, 'random')
    const saved = { ...tournament, matches } as typeof tournament
    store.replaceFromServer(saved)
    assert.equal(store.tournaments[0].matches.length, 1)
    assert.equal(store.tournaments[0].matches[0].side, 'final')
    assert.equal(localStorage.getItem('tkd_tournaments'), before)
  } finally { storage.setItem = savedSetItem }
})

test('a full browser cache does not hide server-loaded leagues', () => {
  storeFixture()
  const leagueStore = useLeagueStore()
  localStorage.setItem('tkd_session', JSON.stringify({ token: 'test', orgId: 'org', userId: 'user' }))
  const storage = globalThis.localStorage
  const savedSetItem = storage.setItem
  storage.setItem = (key: string, value: string) => {
    if (key === 'tkd_leagues') throw new DOMException('Storage quota exceeded', 'QuotaExceededError')
    savedSetItem(key, value)
  }
  try {
    leagueStore.replaceFromBackend([{ league: {
      id: 'league-1', name: 'Test league', gender: 'male', ageCategory: 'بزرگسالان',
      teams: [], athletes: [], groups: [], stages: [], settings: {},
    }, standings: { players: [], teams: [] } }])
    assert.equal(leagueStore.leagues[0].name, 'Test league')
    assert.equal(localStorage.getItem('tkd_leagues'), null)
  } finally { storage.setItem = savedSetItem }
})

test('manual swap waits for server and uses its saved numbers and revision', async () => {
  const { store, tournament } = storeFixture()
  tournament.revision = 7
  tournament.matches = [
    { id:'a',court:1,order:1,matchNumber:1,day:1,round:1,weightCategory:'-54',side:'left',athlete1Id:null,athlete2Id:null },
    { id:'b',court:2,order:2,matchNumber:2,day:1,round:1,weightCategory:'-54',side:'right',athlete1Id:null,athlete2Id:null },
  ]
  localStorage.setItem('tkd_session', JSON.stringify({token:'test',orgId:'org',userId:'user'}))
  const before = JSON.parse(JSON.stringify(tournament))
  const saved = JSON.parse(JSON.stringify(tournament))
  Object.assign(saved.matches[0], {court:2,order:2,matchNumber:2})
  Object.assign(saved.matches[1], {court:1,order:1,matchNumber:1})
  saved.revision = 8
  const originalFetch = globalThis.fetch
  let finish!: (response: Response) => void
  globalThis.fetch = async (_url, options) => {
    assert.equal((options?.headers as Record<string,string>)['If-Match'], '"7"')
    return new Promise<Response>(resolve => { finish = resolve })
  }
  try {
    const request = store.swapMatchPositions(tournament.id, 'a', 'b')
    assert.deepEqual(JSON.parse(JSON.stringify(store.tournaments[0])), before)
    finish(new Response(JSON.stringify(saved), {status:200}))
    await request
    assert.deepEqual(JSON.parse(JSON.stringify(store.tournaments[0])), saved)
    const persisted = JSON.parse(localStorage.getItem('tkd_tournaments')!)[0]
    assert.deepEqual(persisted.matches, saved.matches)
    globalThis.fetch = async () => new Response(JSON.stringify({message:'conflict'}), {status:409})
    await assert.rejects(store.swapMatchPositions(tournament.id, 'a', 'b'), /conflict/)
    assert.deepEqual(JSON.parse(JSON.stringify(store.tournaments[0])), saved)
  } finally { globalThis.fetch = originalFetch }
})

test('saved settings and numbering replace the local tournament only after a confirmed response', async () => {
  const {store,tournament} = storeFixture()
  tournament.revision = 2
  tournament.matches = [{id:'bout',court:1,order:1,day:1,round:1,weightCategory:'-54',side:'final',athlete1Id:null,athlete2Id:null}]
  localStorage.setItem('tkd_session',JSON.stringify({token:'test',orgId:'org',userId:'user'}))
  const before = JSON.parse(JSON.stringify(tournament))
  const originalFetch = globalThis.fetch
  try {
    globalThis.fetch = async (_url,options) => {
      assert.equal((options?.headers as Record<string,string>)['If-Match'],'"2"')
      return new Response(JSON.stringify({message:'rejected'}),{status:409})
    }
    await assert.rejects(store.saveTournamentSettings(tournament.id,{schedule:{mode:'single_court'}}),/rejected/)
    assert.deepEqual(JSON.parse(JSON.stringify(store.tournaments[0])),before)
    const saved = JSON.parse(JSON.stringify(before))
    saved.revision = 3
    saved.matches[0].matchNumber = 21
    saved.settings = {schedule:{mode:'single_court'},numbering:{startAt:21}}
    globalThis.fetch = async (_url,options) => {
      assert.equal((options?.headers as Record<string,string>)['If-Match'],'"2"')
      return new Response(JSON.stringify(saved),{status:200})
    }
    await store.saveTournamentSettings(tournament.id,{schedule:{mode:'single_court'}})
    assert.equal(store.tournaments[0].matches[0].matchNumber,21)
    assert.equal(JSON.parse(localStorage.getItem('tkd_tournaments')!)[0].matches[0].matchNumber,21)
    const numbered = {...saved,revision:4,matches:[{...saved.matches[0],matchNumber:22}]}
    globalThis.fetch = async (_url,options) => {
      assert.equal((options?.headers as Record<string,string>)['If-Match'],'"3"')
      return new Response(JSON.stringify(numbered),{status:200})
    }
    await store.applyMatchNumbering(tournament.id)
    assert.equal(store.tournaments[0].matches[0].matchNumber,22)
  } finally { globalThis.fetch = originalFetch }
})
test('store rejects a weight-category edit after a weigh-in', () => {
  const { store, tournament } = storeFixture()
  assert.deepEqual(store.addAthlete(tournament.id, { name: 'A', club: 'Club', weightCategory: '-54' }), {})
  const a = tournament.athletes[0]
  assert.equal(store.recordWeighIn(tournament.id, a.id, 54).error, undefined)
  assert.ok(store.updateAthlete(tournament.id, { ...a, weightCategory: '-58' }).error)
  assert.equal(tournament.athletes[0].weightCategory, '-54')
})
test('store registers and weighs in a late entrant without changing an active bracket', () => {
  const { store, tournament } = storeFixture()
  for (let i = 0; i < 4; i++) {
    store.addAthlete(tournament.id, { name: `A ${i}`, club: '', weightCategory: '-54' })
    store.recordWeighIn(tournament.id, tournament.athletes[i].id, 54)
  }
  store.drawBracket(tournament.id, 'ranked')
  store.startMatch(tournament.id, tournament.matches.find(m => m.round === 1)!.id)
  const before = JSON.stringify(tournament.matches)
  assert.deepEqual(store.addAthlete(tournament.id, { name: 'Late entrant', club: '', weightCategory: '-54' }), {})
  const late = tournament.athletes[tournament.athletes.length - 1]
  assert.equal(tournament.athletes.length, 5)
  assert.equal(store.recordWeighIn(tournament.id, late.id, 54).error, undefined)
  assert.equal(JSON.stringify(tournament.matches), before)
  assert.ok(!tournament.matches.some(m => m.athlete1Id === late.id || m.athlete2Id === late.id))
})

test('store prevents deleting a bracket participant', () => {
  const { store, tournament } = storeFixture()
  for (let i = 0; i < 2; i++) {
    store.addAthlete(tournament.id, { name: `A ${i}`, club: '', weightCategory: '-54' })
    store.recordWeighIn(tournament.id, tournament.athletes[i].id, 54)
  }
  store.drawBracket(tournament.id, 'ranked')
  assert.ok(store.removeAthlete(tournament.id, tournament.athletes[0].id).error)
  assert.equal(tournament.athletes.length, 2)
})

test('store refuses partial weigh-in draws and simultaneous starts on one court', () => {
  const { store, tournament } = storeFixture()
  for (let i = 0; i < 4; i++) store.addAthlete(tournament.id, { name: `A ${i}`, club: `Club ${i}`, weightCategory: '-54' })
  for (let i = 0; i < 2; i++) store.recordWeighIn(tournament.id, tournament.athletes[i].id, 54)
  assert.ok(store.drawBracket(tournament.id)?.error)
  assert.equal(tournament.matches.length, 0)
  for (let i = 2; i < 4; i++) store.recordWeighIn(tournament.id, tournament.athletes[i].id, 54)
  store.drawBracket(tournament.id, 'ranked')
  const games = tournament.matches.filter(m => m.round === 1)
  store.startMatch(tournament.id, games[0].id)
  store.startMatch(tournament.id, games[1].id)
  assert.equal(tournament.matches.filter(m => m.status === 'ongoing').length, 1)
})

test('store preserves a completed final when correcting an earlier result', () => {
  const { store, tournament } = storeFixture()
  for (let i = 0; i < 4; i++) {
    store.addAthlete(tournament.id, { name: `A ${i}`, club: `Club ${i}`, weightCategory: '-54' })
    store.recordWeighIn(tournament.id, tournament.athletes[i].id, 54)
  }
  store.drawBracket(tournament.id, 'ranked')
  const source = tournament.matches[0]
  for (const match of tournament.matches.filter(m => m.round === 1))
    assert.equal(store.setMatchResult(tournament.id, match.id, { winType: 'WDR', winnerId: match.athlete1Id }).error, undefined)
  const final = tournament.matches.find(m => m.side === 'final')!
  store.setMatchResult(tournament.id, final.id, { winType: 'WDR', winnerId: final.athlete2Id })
  const before = JSON.stringify(tournament.matches)
  assert.ok(store.clearMatchResult(tournament.id, source.id).error)
  assert.ok(store.setMatchResult(tournament.id, source.id, { winType: 'WDR', winnerId: source.athlete2Id }).error)
  assert.equal(JSON.stringify(tournament.matches), before)
})
