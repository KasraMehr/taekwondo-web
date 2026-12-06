<script setup lang="ts">
import { computed } from 'vue'
type Match = { id: string; athlete1Id: string | null; athlete2Id: string | null; winnerId: string | null; court: number; order: number; matchNumber: number | null; status: string; round: number; side: string; weightCategory: string; result: null | { blueId?: string; redId?: string; winType: string; rounds: { winner?: string }[] } }
const props = defineProps<{ match: Match; names: Map<string, { name: string; club?: string }>; selectedId?: string; live?: { score: { blueId: string; redId: string }; round: { number: number }; totals: { blue: number; red: number } } }>()
const ongoing = computed(() => props.match.status === 'ongoing')
const completed = computed(() => props.match.status === 'completed')
const label = computed(() => completed.value ? 'پایان‌یافته' : ongoing.value ? 'در حال برگزاری' : 'در انتظار شروع')
const matchNumber = computed(() => Math.max(1, props.match.matchNumber || props.match.order))
const matchLabel = computed(() => props.match.court > 0 ? `${String.fromCharCode(64 + props.match.court)}${matchNumber.value}` : matchNumber.value.toLocaleString('fa-IR'))
const corners = computed(() => {
  const source = ongoing.value && props.live ? props.live.score : props.match.result
  const ids = [props.match.athlete1Id, props.match.athlete2Id]
  const valid = source?.blueId && source?.redId && source.blueId !== source.redId && ids.includes(source.blueId) && ids.includes(source.redId)
  return [{ color: 'blue', id: valid ? source!.blueId! : ids[0], label: 'آبی' }, { color: 'red', id: valid ? source!.redId! : ids[1], label: 'قرمز' }] as const
})
const hasRounds = computed(() => !!props.match.result?.rounds?.some(r => r.winner === 'blue' || r.winner === 'red'))
const outcome = computed(() => {
  if (!completed.value) return ongoing.value ? (props.live ? `امتیاز راند ${props.live.round.number.toLocaleString('fa-IR')} · نتیجه نهایی نیست` : 'در انتظار دریافت امتیاز زنده') : 'زمان شروع دقیق هنوز اعلام نشده است.'
  const winner = props.names.get(props.match.winnerId || '')?.name
  return winner ? `برنده: ${winner}` : 'نتیجهٔ نهایی هنوز اعلام نشده است.'
})
</script>
<template>
  <article class="game-card" :class="{ live: ongoing, finished: completed }">
    <header><span class="game-id"><small>شماره بازی</small><b dir="ltr">{{ matchLabel }}</b></span><span class="game-status">{{ label }}</span></header>
    <div class="game-location"><strong>{{ match.court > 0 ? `زمین ${String.fromCharCode(64 + match.court)} · ${match.court.toLocaleString('fa-IR')}` : 'زمین هنوز مشخص نشده' }}</strong><span>وزن <b dir="ltr">{{ match.weightCategory }}</b> · {{ match.side === 'final' ? 'فینال' : match.side === 'semifinal' ? 'نیمه‌نهایی' : `دور ${match.round.toLocaleString('fa-IR')}` }}</span></div>
    <p v-if="ongoing && live" class="score-caption">امتیاز زنده · راند {{ live.round.number.toLocaleString('fa-IR') }}</p>
    <p v-else-if="completed && hasRounds" class="score-caption">راندهای برده‌شده</p>
    <div v-for="corner in corners" :key="corner.color" class="competitor" :class="[corner.color, { winner: !!corner.id && match.winnerId === corner.id }]">
      <div><small>{{ corner.label }}<span v-if="corner.id === selectedId"> · بازیکن شما</span></small><strong>{{ names.get(corner.id || '')?.name || 'حریف پس از بازی قبلی مشخص می‌شود' }}</strong><span class="club">{{ names.get(corner.id || '')?.club }}</span></div>
      <span v-if="corner.id && match.winnerId === corner.id" class="winner-tag">برنده</span>
      <b v-if="ongoing && live" class="game-score">{{ live.totals[corner.color].toLocaleString('fa-IR') }}</b>
      <b v-else-if="completed && hasRounds" class="game-score">{{ match.result!.rounds.filter(r => r.winner === corner.color).length.toLocaleString('fa-IR') }}</b>
    </div>
    <footer>{{ outcome }}</footer>
  </article>
</template>
<style scoped>
.game-card{min-width:0;background:#fff;border:1px solid #d7e1eb;border-radius:16px;overflow:hidden;color:#173451}.game-card.live{border:2px solid #159c7a}.game-card header{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:16px 18px 12px}.game-id{display:flex;align-items:center;gap:10px}.game-id small{font-size:11px;color:#64748b}.game-id b{font-size:27px;line-height:1.2}.game-status{font-size:11px;background:#eef2f7;padding:5px 9px;border-radius:7px;color:#566e85;white-space:nowrap}.live .game-status{background:#087d60;color:#fff}.game-location{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:6px;padding:0 18px 14px;border-bottom:1px solid #e8edf3}.game-location strong{font-size:14px}.game-location span{font-size:11px;color:#64748b}.score-caption{text-align:left;padding:9px 18px 0;font-size:10px;color:#5a7188}.competitor{display:flex;align-items:center;gap:10px;margin:10px 12px;padding:12px;border-radius:10px;background:#edf4ff;border-right:3px solid #3477d5}.competitor.red{background:#fff1f4;border-right-color:#da4769}.competitor>div{flex:1;min-width:0}.competitor small{display:block;font-size:10px;color:#587796;margin-bottom:3px}.competitor strong{display:block;font-size:15px;line-height:1.7;overflow-wrap:anywhere}.club{display:block;color:#63768a;font-size:11px;margin-top:2px}.game-score{font-size:30px;font-variant-numeric:tabular-nums;color:#245eaf}.red .game-score{color:#b22b50}.winner-tag{font-size:10px;font-weight:800;color:#086849;background:#ccf0df;border-radius:5px;padding:4px 6px}.game-card footer{font-size:11px;color:#61768c;padding:12px 18px;border-top:1px solid #e8edf3;background:#fafcfe;line-height:1.9}.finished footer{color:#087252}.winner strong{font-weight:900}
</style>
