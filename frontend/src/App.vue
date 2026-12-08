<script setup lang="ts">
import { onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { ApiError } from './api'
import { usePoomsaeStore } from './stores/poomsae'
import type { PoomsaeTab } from './stores/ui'
import PoomsaePage from './components/Poomsae/PoomsaePage.vue'
import { useUiStore } from './stores/ui'
import { useTournamentStore } from './stores/tournament'
import { useLeagueStore } from './stores/league'
import HomePage from './components/HomePage.vue'
import TournamentPage from './components/TournamentPage.vue'
import LeaguePage from './components/League/LeaguePage.vue'
import PoomsaeLeaguePage from './components/Poomsae/PoomsaeLeaguePage.vue'
import TeamTournamentPage from './components/TeamTournoment/TeamTournamentPage.vue'
import { loadWebLeagues, loadWebTournaments, loginWeb, savedSession, saveSession } from './webApi'
import PublicOVR from './components/PublicOVR.vue'
import PublicCompetitions from './components/PublicCompetitions.vue'
import PublicLanding from './components/PublicLanding.vue'
import WeighInOVR from './components/WeighInOVR.vue'
import AthletePortal from './components/AthletePortal.vue'
import { webApi } from './webApi'

const ui = useUiStore()
const tournamentStore = useTournamentStore()
const leagueStore = useLeagueStore()
const poomsaeStore = usePoomsaeStore()
const ready = ref(false)
const session = ref(savedSession())
const loading = ref(false)
const error = ref('')
const form = reactive({ email: '', password: '' })
const portal = ref<any>(null)
async function refreshPortal(){ portal.value = await webApi().call('/athlete-portal') }
const isPublicOVR = /^\/ovr(?:\/[1-9]\d*)?\/?$/i.test(location.pathname)
const isPublicCompetitions = /^\/competitions(?:\/[^/]+)?\/?$/i.test(location.pathname)
const isLanding = /^\/$/.test(location.pathname)
const isWeighInOVR = /^\/ovr\/weigh-in(?:\/[1-9]\d*)?\/?$/i.test(location.pathname)
function applyUrl(){
  const parts=location.pathname.split('/').filter(Boolean)
  if(parts[0]==='poomsae-leagues'&&parts[1]){ui.poomsaeLeagueId=parts[1];ui.poomsaeLeagueTab=(['overview','weeks','standings','backup'].includes(parts[2])?parts[2]:'overview') as any;ui.page='poomsaeLeague';return}
  if(parts[0]==='poomsae') { ui.homeSection='poomsae'; if(parts[1]) { ui.poomsaeEventId=parts[1]; ui.poomsaeDivisionId=new URLSearchParams(location.search).get('division')||''; ui.poomsaeTab=(['athletes','draw','scores','standings','print','settings'].includes(parts[2])?parts[2]:'athletes') as PoomsaeTab; ui.page='poomsae' } else ui.goHome(); return }
  if(parts[0]==='tournaments'&&parts[1]&&tournamentStore.tournaments.some(t=>t.id===parts[1])){tournamentStore.selectTournament(parts[1]);ui.page='tournament';ui.tab=(parts[2]||'settings') as any;return}
  if(parts[0]==='leagues'&&parts[1]&&leagueStore.leagues.some(l=>l.id===parts[1])){leagueStore.selectLeague(parts[1]);ui.page='league';ui.leagueTab=(parts[2]||'setup') as any;return}
  ui.goHome()
}
function currentUrl(){if(ui.page==='poomsaeLeague'&&ui.poomsaeLeagueId)return `/poomsae-leagues/${ui.poomsaeLeagueId}${ui.poomsaeLeagueTab==='overview'?'':`/${ui.poomsaeLeagueTab}`}`;if(ui.page==='poomsae'&&ui.poomsaeEventId)return `/poomsae/${ui.poomsaeEventId}/${ui.poomsaeTab}${ui.poomsaeDivisionId?'?division='+encodeURIComponent(ui.poomsaeDivisionId):''}`;if(ui.page==='tournament'&&tournamentStore.currentTournamentId)return`/tournaments/${tournamentStore.currentTournamentId}${ui.tab==='settings'?'':`/${ui.tab}`}`;if(ui.page==='league'&&leagueStore.currentLeagueId)return`/leagues/${leagueStore.currentLeagueId}${ui.leagueTab==='setup'?'':`/${ui.leagueTab}`}`;return ui.homeSection==='poomsae'?'/poomsae':'/admin'}
async function hydrate(){
  loading.value=true;ready.value=false;error.value=''
  try {
    await refreshPortal()
    if (portal.value?.role === 'athlete') { ready.value=true; return }
    const [items,leagues]=await Promise.allSettled([loadWebTournaments(),loadWebLeagues()])
    for(const result of [items,leagues]) if(result.status==='rejected' && (!(result.reason instanceof ApiError)||result.reason.status!==403)) throw result.reason
    if(items.status==='fulfilled'){tournamentStore.tournaments.splice(0,tournamentStore.tournaments.length,...items.value as any);tournamentStore.save()}
    else tournamentStore.tournaments.splice(0)
    if(leagues.status==='fulfilled')leagueStore.replaceFromBackend(leagues.value)
    else leagueStore.replaceFromBackend([])
    applyUrl()
  }catch(e:any){const message=e?.message||'دریافت اطلاعات ناموفق بود';if((e instanceof ApiError&&e.status===401)||/session expired|authentication required|invalid session/i.test(message)){saveSession(null);session.value=null;ui.goHome();error.value=''}else{error.value=message;applyUrl()}}finally{loading.value=false;ready.value=true}
}
async function submitLogin(){loading.value=true;error.value='';try{session.value=await loginWeb(form.email,form.password);await hydrate();if(session.value&&location.pathname==='/login')history.replaceState({},'',currentUrl())}catch(e:any){error.value=e?.message||'ورود ناموفق بود'}finally{loading.value=false}}
function logout(){if(poomsaeStore.dirtyCount&&!confirm('نمرهٔ ذخیره‌نشده دارید. بدون ذخیره خارج می‌شوید؟'))return;poomsaeStore.reset();saveSession(null);session.value=null;portal.value=null;error.value='';ui.goHome()}
onMounted(()=>{if(session.value && !isLanding && !isPublicOVR && !isWeighInOVR && !isPublicCompetitions)hydrate()})
onMounted(()=>window.addEventListener('popstate',applyUrl))
function beforeLeave(e:BeforeUnloadEvent){if(poomsaeStore.dirtyCount){e.preventDefault();e.returnValue=''}}
onMounted(()=>window.addEventListener('beforeunload',beforeLeave))
onUnmounted(()=>{window.removeEventListener('popstate',applyUrl);window.removeEventListener('beforeunload',beforeLeave)})
watch([()=>ui.page,()=>ui.tab,()=>ui.leagueTab,()=>ui.poomsaeLeagueId,()=>ui.poomsaeLeagueTab,()=>ui.homeSection,()=>ui.poomsaeEventId,()=>ui.poomsaeDivisionId,()=>ui.poomsaeTab,()=>tournamentStore.currentTournamentId,()=>leagueStore.currentLeagueId],()=>{if(!ready.value)return;const url=currentUrl();if(location.pathname+location.search!==url)history.pushState({},'',url)})
</script>

<template>
  <PublicLanding v-if="isLanding" />
  <PublicCompetitions v-else-if="isPublicCompetitions" />
  <WeighInOVR v-else-if="isWeighInOVR" />
  <PublicOVR v-else-if="isPublicOVR" />
  <div v-else-if="!session" class="flex min-h-screen items-center justify-center bg-slate-100 px-4 text-slate-800">
    <form class="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-7 shadow-xl" @submit.prevent="submitLogin">
      <div class="mb-6 text-center"><div class="text-5xl">🥋</div><h1 class="mt-3 text-xl font-bold">قرعه‌کشی مسابقات تکواندو</h1><p class="mt-2 text-sm text-slate-500">ورود به پنل هیئت برگزاری</p></div>
      <label class="mb-4 block text-sm font-medium">ایمیل<input v-model="form.email" class="input mt-1" type="email" required></label>
      <label class="mb-4 block text-sm font-medium">رمز عبور<input v-model="form.password" class="input mt-1" type="password" required></label>
      <p v-if="error" class="mb-3 rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</p>
      <button class="w-full rounded-lg bg-blue-600 py-2.5 font-medium text-white hover:bg-blue-700 disabled:opacity-60" :disabled="loading">{{ loading?'در حال ورود…':'ورود' }}</button>
      <a href="/competitions" class="mt-5 block text-center text-sm font-bold text-teal-700">مشاهده عمومی مسابقات، جدول‌ها و نتایج ←</a>
    </form>
  </div>
  <div v-else class="min-h-screen bg-slate-100 text-slate-800">
    <header v-if="portal?.role !== 'athlete'" class="bg-slate-900 text-white shadow-lg">
      <div class="mx-auto flex max-w-6xl items-center justify-between px-6 py-4">
        <h1 class="text-xl font-bold">🥋 قرعه‌کشی مسابقات تکواندو</h1>
        <div class="flex items-center gap-2"><a href="/competitions" class="rounded-lg bg-teal-700 px-3 py-2 text-sm">مسابقات عمومی</a><button v-if="ui.page !== 'home'" @click="ui.goHome()"
                class="rounded-lg bg-slate-700 px-4 py-2 text-sm transition hover:bg-slate-600">
          → بازگشت به لیست مسابقات
        </button><button @click="logout" class="rounded-lg border border-slate-600 px-3 py-2 text-sm hover:bg-slate-800">خروج</button></div>
      </div>
    </header>
    <main :class="portal?.role === 'athlete' ? 'athlete-main' : 'mx-auto max-w-6xl px-6 py-8'">
      <div v-if="loading" class="mb-4 rounded-lg bg-blue-50 p-3 text-sm text-blue-700">در حال همگام‌سازی با سرور…</div>
      <div v-if="error" class="mb-4 rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</div>
      <AthletePortal v-if="ready && portal?.role === 'athlete' && portal?.profile" :data="portal" @refresh="refreshPortal" @logout="logout" />
      <div v-else-if="ready && portal?.role === 'athlete'" class="rounded-xl bg-white p-6">پروفایل ورزشکار به حساب شما متصل نشده است. از مسئول برگزاری بخواهید حساب‌تان را به پروفایل ورزشکار وصل کند.</div>
      <HomePage v-else-if="ready && ui.page === 'home'" />
      <TournamentPage v-if="ui.page === 'tournament'" />
      <TeamTournamentPage v-else-if="ui.page === 'teamTournament'" />
      <LeaguePage v-else-if="ui.page === 'league'" />
      <PoomsaeLeaguePage v-else-if="ready && ui.page === 'poomsaeLeague'" />
      <PoomsaePage v-else-if="ready && ui.page === 'poomsae'" />
    </main>
  </div>
</template>
