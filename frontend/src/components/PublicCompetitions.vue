<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import LiveScores from './LiveScores.vue'
import PublicPlayerFinder from './PublicPlayerFinder.vue'
import PublicMatchCard from './PublicMatchCard.vue'
import PublicRanking from './PublicRanking.vue'
import BracketPdfExport from './BracketPdfExport.vue'
import PublicIcon from './PublicIcon.vue'
import type { Match as BracketMatch, Tournament } from '../types'
import { competitionPeriod, tehranDate } from '../utils/publicCompetition'
import { normalizeText } from '../utils/athleteImport'

type Athlete={id:string;name:string;club:string;weightCategory:string}
type Match={id:string;athlete1Id:string|null;athlete2Id:string|null;winnerId:string|null;court:number;order:number;matchNumber:number|null;status:string;round:number;side:string;weightCategory:string;nextMatchId:string|null;isBye:boolean;result:null|{blueId?:string;redId?:string;winType:string;rounds:{winner?:string}[]}}
type Standing={rank:number;name:string;clubName?:string;coachName?:string;weightCategory?:string;groupName?:string;totalPoints:number;gold:number;silver:number;bronze:number;wins:number;losses:number}
type Competition={id:string;name:string;date:string;gender:string;ageCategory:string;leagueName:string;organizer?:string;courts:number}
type Detail=Competition&{eventDates?:string[];athletes:Athlete[];matches:Match[];standings:{players:Standing[];teams:Standing[]};rankingScope:string;scoring:{gold:number;silver:number;bronze:number;winPoint:number;weighInPoint:number;countWin:boolean;countWeighIn:boolean}}
const id=location.pathname.split('/').filter(Boolean)[1]||''
const tabs=[{id:'results',label:'بازی‌ها'},{id:'bracket',label:'جدول مسابقه'},{id:'players',label:'رتبه بازیکنان'},{id:'teams',label:'رتبه تیم‌ها'}]
const initial=new URLSearchParams(location.search).get('tab')||'results'
const tab=ref(tabs.some(t=>t.id===initial)?initial:'results')
const items=ref<Competition[]>([]), detail=ref<Detail|null>(null), loading=ref(true), error=ref(''), query=ref(''), hasMore=ref(false), weight=ref(''), updated=ref('')
const today=ref(tehranDate()), personQuery=ref(''), resultStatus=ref('all')
const selectedId=ref(''), visibleCount=ref(12)
const selectedPlayer=computed(()=>detail.value?.athletes.find(a=>a.id===selectedId.value))
function choosePlayer(value:string){selectedId.value=value;weight.value='';personQuery.value='';resultStatus.value='all';visibleCount.value=12}
watch([weight,personQuery,resultStatus,selectedId],()=>visibleCount.value=12)
const playerGames=computed(()=>(detail.value?.matches??[]).filter(m=>!m.isBye&&(m.athlete1Id===selectedId.value||m.athlete2Id===selectedId.value)))
const nextGame=computed(()=>playerGames.value.filter(m=>m.status!=='completed').sort((a,b)=>(a.status==='ongoing'?-1:b.status==='ongoing'?1:0)||a.round-b.round||a.order-b.order)[0])
const playerMessage=computed(()=>nextGame.value?(nextGame.value.status==='ongoing'?'بازی شما در حال برگزاری است.':'بازی بعدیِ مشخص‌شدهٔ شما'):'بازی در انتظاری برای شما ثبت نشده؛ نتایج و مسیر صعود را بررسی کنید.')
const resultFilters=[{id:'all',label:'همه بازی‌ها'},{id:'ongoing',label:'در حال برگزاری'},{id:'completed',label:'پایان‌یافته'},{id:'pending',label:'در انتظار'}]
const submittedQuery=ref('')
let dateTimer:ReturnType<typeof setInterval>|undefined
const period=(date:string)=>competitionPeriod(date,today.value)
const todayItems=computed(()=>items.value.filter(item=>period(item.date)==='today'))
const pastItems=computed(()=>items.value.filter(item=>period(item.date)==='past'))
const listSections=computed(()=>[
  {key:'today',title:'مسابقات امروز',hint:'جدول و نتایج مسابقه‌های امروز را از اینجا دنبال کنید.',items:todayItems.value},
  {key:'past',title:'آرشیو مسابقات',hint:'جدول، نتیجه و رتبه‌بندی مسابقات برگزارشده را مرور کنید.',items:pastItems.value},
].filter(section=>section.items.length))
const periodLabel=(date:string)=>({today:'امروز',upcoming:'پیش رو',past:'روزهای گذشته'}[period(date)])
const competitionLink=(value:string,section='results')=>`/competitions/${encodeURIComponent(value)}?tab=${section}`
const contains=(values:(string|undefined)[])=>normalizeText(values.filter(Boolean).join(' ')).includes(normalizeText(personQuery.value))
let timer:number|undefined, controller:AbortController|undefined, stopped=false, sequence=0
async function load(append=false){
  if(!append)submittedQuery.value=query.value.trim()
  const current=++sequence
  controller?.abort();controller=new AbortController()
  loading.value=true
  try{
    const url=id?`/api/v1/public/competitions/${encodeURIComponent(id)}`:`/api/v1/public/competitions?q=${encodeURIComponent(submittedQuery.value)}&offset=${append?items.value.length:0}`
    const response=await fetch(url,{signal:controller.signal,cache:'no-store'})
    if(!response.ok)throw new Error(response.status===404?'مسابقه پیدا نشد.':'دریافت اطلاعات ناموفق بود؛ دوباره تلاش کنید.')
    const data=await response.json()
    if(stopped||current!==sequence)return
    if(id)detail.value=data;else{items.value=append?[...items.value,...data.items]:data.items;hasMore.value=data.hasMore}
    updated.value=new Date().toLocaleTimeString('fa-IR');error.value=''
  }catch(e:any){if(e.name!=='AbortError'&&current===sequence)error.value=e.message}
  finally{if(current===sequence)loading.value=false}
}
async function poll(){await load();if(!stopped)timer=window.setTimeout(poll,5000)}
function selectTab(value:string){personQuery.value='';weight.value='';tab.value=value;history.replaceState({},'',`${location.pathname}?tab=${value}`)}
const onPop=()=>{const value=new URLSearchParams(location.search).get('tab');tab.value=tabs.some(t=>t.id===value)?value!:'results'}
onMounted(()=>{if(id)void poll();else void load();window.addEventListener('popstate',onPop);dateTimer=setInterval(()=>{const day=tehranDate();if(day!==today.value){today.value=day;void load()}},60000)})
onUnmounted(()=>{stopped=true;controller?.abort();clearTimeout(timer);clearInterval(dateTimer);window.removeEventListener('popstate',onPop)})
const names=computed(()=>new Map(detail.value?.athletes.map(a=>[a.id,a])??[]))
const weights=computed(()=>[...new Set(detail.value?.matches.map(m=>m.weightCategory)??[])])
const matches=computed(()=>(detail.value?.matches??[]).filter(m=>!weight.value||m.weightCategory===weight.value))
const publicTournament=computed(()=>detail.value?{...detail.value,matches:detail.value.matches.map(m=>({ ...m, matchNumber:m.matchNumber&&m.matchNumber>0?m.matchNumber:Math.max(1,m.order), order:Math.max(1,m.order) })) as unknown as BracketMatch[],leagueId:detail.value.rankingScope==='league'?'league':null} as unknown as Tournament:undefined)
const results=computed(()=>matches.value.filter(m=>!m.isBye&&(!selectedId.value||m.athlete1Id===selectedId.value||m.athlete2Id===selectedId.value)&&(resultStatus.value==='all'||m.status===resultStatus.value)&&contains([names.value.get(m.athlete1Id||'')?.name,names.value.get(m.athlete2Id||'')?.name,names.value.get(m.athlete1Id||'')?.club,names.value.get(m.athlete2Id||'')?.club])).sort((a,b)=>({ongoing:0,completed:1,pending:2}[a.status]??2)-({ongoing:0,completed:1,pending:2}[b.status]??2)||(a.matchNumber??a.order)-(b.matchNumber??b.order)))
const ranking=computed(()=>(detail.value?.standings[tab.value==='teams'?'teams':'players']??[]).filter(p=>(tab.value==='teams'||!weight.value||p.weightCategory===weight.value)&&contains([p.name,p.clubName,p.coachName])))
const completed=computed(()=>detail.value?.matches.filter(m=>!m.isBye&&m.status==='completed').length??0)
const totalGames=computed(()=>detail.value?.matches.filter(m=>!m.isBye).length??0)
const ongoing=computed(()=>detail.value?.matches.filter(m=>!m.isBye&&m.status==='ongoing').length??0)
const number=(m:Match)=>m.matchNumber&&m.matchNumber>0?m.matchNumber:Math.max(1,m.order)
const gameLabel=(m:Match)=>m.court>0?`${String.fromCharCode(64+m.court)}${number(m)}`:number(m).toLocaleString('fa-IR')
function participant(m:Match,slot:1|2){const athlete=names.value.get((slot===1?m.athlete1Id:m.athlete2Id)||'');if(athlete)return athlete.name;return m.isBye?'استراحت':'در انتظار صعود'}
const dateLabel=(value:string)=>new Date(value.slice(0,10)+'T12:00:00+03:30').toLocaleDateString('fa-IR',{timeZone:'Asia/Tehran',day:'numeric',month:'long',year:'numeric'})
const detailDateLabel=computed(()=>{
  if(!detail.value)return ''
  const dates=detail.value.eventDates?.filter(Boolean)??[]
  return period(detail.value.date)==='past'&&dates.length>1
    ? `${dateLabel(dates[0])} تا ${dateLabel(dates[dates.length-1])}`
    : dateLabel(detail.value.date)
})
</script>

<template>
  <div dir="rtl" class="public-hub">
    <header class="site-header">
      <div class="page-width header-inner">
        <a href="/competitions" class="brand"><span class="brand-mark" aria-hidden="true">TKD</span><span>مسابقات تکواندو<small>همراه شما، کنار زمین</small></span></a>
        <a v-if="id" href="/competitions" class="back-link">همهٔ مسابقات</a>
        <a v-else href="/" class="back-link">معرفی سامانه</a>
      </div>
    </header>
    <main class="page-width main-content">
      <template v-if="!id">
        <section class="discovery-hero"><div><span class="eyebrow">از اولین مبارزه تا سکوی قهرمانی</span><h1>نبض مسابقات،<br><em>همین‌جا.</em></h1><p>بازی بازیکن خود را پیدا کنید، نتیجه‌ها را زنده ببینید و مسیر رسیدن به فینال را دنبال کنید.</p></div><div class="discovery-mark" aria-hidden="true"><PublicIcon name="bracket"/><span>TAEKWONDO</span><b>LIVE CENTER</b></div></section>
        <form class="search-panel search-row" role="search" @submit.prevent="load()"><label class="sr-only" for="competition-search">جستجوی مسابقات و آرشیو</label><PublicIcon name="search"/><input id="competition-search" v-model="query" type="search" placeholder="نام مسابقه یا لیگ را در امروز و آرشیو جستجو کنید…"><button class="primary-button" :disabled="loading">جستجو</button></form>
        <section v-for="section in listSections" :id="section.key==='today'?'today-competitions':undefined" :key="section.key" class="competition-section">
          <div class="section-heading"><div><h2><span v-if="section.key==='today'" class="today-dot" aria-hidden="true"></span>{{section.title}}</h2><p>{{section.hint}}</p></div><span class="count-badge">{{section.items.length.toLocaleString('fa-IR')}} مسابقه</span></div>
          <div class="competition-grid"><article v-for="item in section.items" :key="item.id" class="competition-card" :class="{'today-card':section.key==='today'}">
            <div class="card-top"><span class="event-kind"><span class="event-icon"><PublicIcon name="bracket"/></span>{{item.leagueName||'تورنومنت'}}</span><span class="date-badge" :class="{'today-badge':section.key==='today'}">{{periodLabel(item.date)}}</span></div>
            <h3><a :href="competitionLink(item.id)">{{item.name}}</a></h3>
            <p class="event-date"><PublicIcon name="calendar"/>{{dateLabel(item.date)}}</p>
            <div class="event-tags"><span>{{item.ageCategory}}</span><span>{{item.gender==='male'?'پسران / آقایان':'دختران / بانوان'}}</span><span>{{item.courts.toLocaleString('fa-IR')}} زمین</span></div>
            <p v-if="item.organizer" class="organizer">برگزارکننده: {{item.organizer}}</p>
            <div class="card-actions"><a :href="competitionLink(item.id)" class="primary-button">ورود به مسابقه ←</a><a :href="competitionLink(item.id,'bracket')" class="secondary-button">جدول مسابقه</a></div>
            <div class="card-shortcuts"><a :href="competitionLink(item.id,'players')"><PublicIcon name="players"/>رتبهٔ بازیکن‌ها</a><a :href="competitionLink(item.id,'teams')"><PublicIcon name="teams"/>رتبهٔ تیم‌ها</a></div>
          </article></div>
        </section>
        <div v-if="!loading&&!error&&!items.length" class="empty-state"><strong>مسابقه‌ای پیدا نشد</strong><p>نام مسابقه یا لیگ دیگری را جستجو کنید.</p><button v-if="query" class="secondary-button" @click="query='';load()">نمایش همه مسابقات</button></div>
        <div v-if="hasMore" class="load-more"><button :disabled="loading" class="secondary-button" @click="load(true)">نمایش مسابقات بیشتر ↓</button></div>
      </template>
      <template v-else-if="detail">
        <section class="event-heading compact-event" :class="{'event-today':period(detail.date)==='today'}">
          <div class="card-top"><span class="eyebrow">{{detail.leagueName||'تورنومنت تکواندو'}}</span><span class="date-badge" :class="{'today-badge':period(detail.date)==='today'}">{{periodLabel(detail.date)}}</span></div>
          <h1>{{detail.name}}</h1><p>{{detailDateLabel}} · {{detail.ageCategory}} · {{detail.gender==='male'?'پسران / آقایان':'دختران / بانوان'}}</p>
          <div class="event-inline-stats"><span v-if="period(detail.date)==='today'"><b>{{ongoing.toLocaleString('fa-IR')}}</b> بازی زنده</span><span>{{completed.toLocaleString('fa-IR')}} از {{totalGames.toLocaleString('fa-IR')}} بازی تمام شده</span><a v-if="period(detail.date)==='today'" :href="'/ovr?tournamentId='+encodeURIComponent(detail.id)" target="_blank" rel="noopener">نمایش زمین‌ها ↗</a></div>
          <p v-if="period(detail.date)==='today'" class="update-status" :class="{'connection-error':error}"><span class="status-dot" aria-hidden="true"></span>{{error?'ارتباط قطع شده؛ اطلاعات ممکن است قدیمی باشد':'به‌روزرسانی خودکار · آخرین دریافت '+updated}}</p>
        </section>
        <PublicPlayerFinder v-if="tab==='results'||tab==='bracket'" :athletes="detail.athletes" :selected-id="selectedId" @select="choosePlayer" />
        <nav class="competition-tabs simple-tabs" aria-label="بخش‌های مسابقه"><button v-for="item in tabs" :key="item.id" :aria-pressed="tab===item.id" :class="{'selected':tab===item.id}" @click="selectTab(item.id)"><PublicIcon :name="item.id" class="tab-icon"/>{{item.label}}</button></nav>
        <div v-if="tab==='players'||tab==='teams'" class="filter-panel"><label class="person-search" for="person-search">{{tab==='teams'?'جستجوی رتبهٔ تیم':'جستجوی رتبهٔ بازیکن'}}<input id="person-search" v-model="personQuery" type="search" :placeholder="tab==='teams'?'نام تیم یا باشگاه…':'نام بازیکن، تیم یا مربی…'"></label><label v-if="tab!=='teams'" for="weight-filter">دستهٔ وزنی<select id="weight-filter" v-model="weight"><option value="">همه وزن‌ها</option><option v-for="w in weights" :key="w" :value="w">{{w}}</option></select></label><button v-if="personQuery||weight" class="text-link" @click="personQuery='';weight=''">پاک کردن فیلترها</button></div>
        <template v-if="tab==='bracket'"><div class="section-heading"><div><h2>{{selectedPlayer?'جدول وزن بازیکن شما':'جدول مسابقه'}}</h2><p>برای خواندن نام‌ها از + استفاده کنید. بازی‌های بازیکن انتخاب‌شده کادر سبز دارند.</p></div></div><BracketPdfExport :public-tournament="publicTournament" :selected-athlete-id="selectedId" hide-player-finder /></template>
        <LiveScores v-else-if="tab==='results'" :tournament-id="detail.id" :enabled="period(detail.date)==='today'" :matches="detail.matches" :names="names" :courts="detail.courts" v-slot="{scores,error:liveError}"><section class="results-section">
          <p v-if="liveError" role="status" class="error-message">{{liveError}}</p>
          <div v-if="selectedPlayer" class="my-game-summary"><div><small>{{selectedPlayer.name}}</small><h2>{{playerMessage}}</h2><p v-if="nextGame">بازی <b dir="ltr">{{gameLabel(nextGame)}}</b> · {{nextGame.court>0?'زمین '+String.fromCharCode(64+nextGame.court)+' ('+nextGame.court.toLocaleString('fa-IR')+')':'زمین هنوز مشخص نشده'}} · حریف: <b>{{participant(nextGame,nextGame.athlete1Id===selectedId?2:1)}}</b></p></div><button class="secondary-button" @click="selectTab('bracket')">دیدن مسیر در جدول ←</button></div>
          <div class="games-toolbar"><div><h2>{{selectedPlayer?'بازی‌های '+selectedPlayer.name:'بازی‌ها و نتایج'}}</h2><p>{{selectedPlayer?'امتیاز و نتیجهٔ هر بازی در همان کارت نمایش داده می‌شود.':'ابتدا بازی‌های زنده، سپس نتیجه‌ها و بازی‌های در انتظار.'}}</p></div><label v-if="!selectedPlayer" for="game-weight">وزن<select id="game-weight" v-model="weight"><option value="">همه وزن‌ها</option><option v-for="w in weights" :key="w" :value="w">{{w}}</option></select></label></div>
          <div class="result-filters" role="group" aria-label="وضعیت بازی‌ها"><button v-for="filter in resultFilters" :key="filter.id" :aria-pressed="resultStatus===filter.id" @click="resultStatus=filter.id">{{filter.label}}</button></div>
          <p class="results-count" role="status">{{results.length.toLocaleString('fa-IR')}} بازی{{selectedPlayer?' برای بازیکن انتخاب‌شده':''}}</p>
          <div class="results-grid" :class="{'player-games':selectedPlayer}"><PublicMatchCard v-for="m in results.slice(0,visibleCount)" :key="m.id" :match="m" :names="names" :selected-id="selectedId" :live="scores[m.id]" /></div>
          <div v-if="results.length>visibleCount" class="load-more"><button class="secondary-button" @click="visibleCount+=12">نمایش بازی‌های بیشتر ({{(results.length-visibleCount).toLocaleString('fa-IR')}} بازی)</button></div>
          <div v-if="!results.length" class="empty-state"><strong>{{personQuery||weight||resultStatus!=='all'?'بازی‌ای با این مشخصات پیدا نشد':'هنوز بازی‌ای برای نمایش وجود ندارد'}}</strong><p>{{personQuery||weight||resultStatus!=='all'?'نام، دستهٔ وزنی یا وضعیت بازی را تغییر دهید.':'پس از آماده‌شدن برنامه، بازی‌ها اینجا نمایش داده می‌شوند.'}}</p></div>
        </section></LiveScores>
        <template v-else>
          <section class="ranking-section"><div class="section-heading"><div><h2>{{tab==='teams'?'رتبه‌بندی تیم‌ها':'رتبه‌بندی بازیکن‌ها'}}</h2><p>{{detail.rankingScope==='league'?'امتیازهای کل لیگ '+detail.leagueName:'امتیازهای همین تورنومنت'}}</p></div></div>
            <PublicRanking :rows="ranking" :teams="tab==='teams'" />
            <div v-if="!ranking.length" class="empty-state">{{personQuery||weight?'نتیجه‌ای با این مشخصات پیدا نشد.':'هنوز امتیازی ثبت نشده است.'}}</div>
            <details class="scoring-help"><summary>امتیازها چطور محاسبه می‌شوند؟</summary><p>طلا {{detail.scoring.gold}}، نقره {{detail.scoring.silver}}، برنز {{detail.scoring.bronze}}، هر برد {{detail.scoring.countWin?detail.scoring.winPoint:0}} و وزن‌کشی {{detail.scoring.countWeighIn?detail.scoring.weighInPoint:0}} امتیاز. مدال‌ها پس از تکمیل جدول هر وزن ثبت می‌شوند؛ بازندهٔ نیمه‌نهایی مقابل قهرمان سوم و بازندهٔ نیمه‌نهایی مقابل نایب‌قهرمان چهارم است و هر دو برنز می‌گیرند.</p></details>
          </section>
        </template>
      </template>
      <p v-if="loading&&!detail" role="status" class="loading-message">در حال دریافت مسابقات…</p>
      <div v-if="error" role="alert" class="error-message">{{error}} <button class="text-link" @click="load()">تلاش دوباره</button></div>
    </main>
    <footer class="site-footer page-width"><span>مسابقات تکواندو</span><span>کنار بازیکن‌ها، مربی‌ها و خانواده‌ها</span></footer>
  </div>
</template>

<style scoped>
.bracket-art{width:290px;max-width:100%;text-align:center;background:radial-gradient(ellipse,#edf6fc 0,transparent 70%);padding-bottom:12px}
.bracket-art svg{width:100%;height:auto}
.bracket-art>span{font-size:12px;font-weight:700;color:#426b68;letter-spacing:.2px}
.today-date{display:flex;align-items:center;gap:8px;padding:9px 14px;border:1px solid #dbe9e4;border-radius:12px;background:#fff;color:#42665d;font-size:12px}
.today-date svg{width:18px;height:18px}
.guide-cards{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px}
.guide-cards article{position:relative;display:flex;align-items:start;gap:13px;padding:21px 18px;background:#fff;border:1px solid #e0e9ee;border-radius:18px;box-shadow:0 4px 18px #273e5104}
.guide-cards h2{font-size:14px;font-weight:800;margin-bottom:6px;color:#334155}
.guide-cards p{font-size:11px;color:#64748b;line-height:2;max-width:240px}
.feature-icon{display:grid;place-items:center;width:42px;height:42px;flex-shrink:0;border-radius:13px;background:#e8f5ef;color:#28806a;border:1px solid #d3eade}
.blue-icon{background:#edf4fe;color:#4d77aa;border-color:#dbe6f5}
.purple-icon{background:#f3effa;color:#82649f;border-color:#e8def2}
.guide-number{position:absolute;left:12px;top:9px;font-size:11px;color:#b4c2cd}
.event-kind{display:flex;align-items:center;gap:9px}
.event-icon{display:grid;place-items:center;width:34px;height:34px;border-radius:10px;background:#edf5f4;color:#438477}
.event-icon svg{width:19px;height:19px}
.event-date{display:flex;align-items:center;gap:7px}
.event-date svg{width:17px;height:17px;color:#759591}
.card-shortcuts{display:flex;flex-wrap:wrap;gap:18px;border-top:1px solid #e9eef2;margin-top:18px;padding-top:14px}
.card-shortcuts a{display:flex;align-items:center;gap:6px;font-size:11px;color:#587084;padding:3px 0}
.card-shortcuts a:hover{color:#0f766e}
.card-shortcuts svg{width:17px;height:17px}
.competition-tabs .tab-icon{display:inline-block;vertical-align:middle;margin-left:8px;width:21px;height:21px}
#today-competitions .competition-grid{grid-template-columns:repeat(auto-fit,minmax(min(100%,360px),1fr))}
#today-competitions .card-actions{max-width:440px;width:100%}
.public-hub{min-height:100vh;background:linear-gradient(180deg,#f4faf7 0,#fafbfc 540px);color:#1e293b;font-family:Vazirmatn,sans-serif;font-size:14px;line-height:1.7}
.page-width{width:min(1240px,100%);margin:auto;padding-inline:24px}
.site-header{background:#fff;border-bottom:1px solid #e8edf0}
.header-inner{display:flex;align-items:center;justify-content:space-between;gap:16px;min-height:92px}
.brand{display:flex;align-items:center;gap:12px;font-size:17px;font-weight:900;color:#173c39}
.brand small{display:block;font-size:11px;font-weight:400;color:#64748b;margin-top:2px}
.brand-mark{display:grid;place-items:center;width:46px;height:46px;border-radius:15px;background:linear-gradient(145deg,#d8f3e7,#e8f2fc);border:1px solid #cce5dd;color:#0f766e;font-size:14px;letter-spacing:1px;box-shadow:0 3px 10px #1a766b0a}
.header-note,.back-link{font-size:12px;color:#64748b}
.back-link{padding:10px;border:1px solid #e2e8f0;border-radius:12px}
.main-content{padding-block:36px 70px;display:flex;flex-direction:column;gap:28px}
.welcome{display:flex;justify-content:space-between;gap:40px;padding:24px 4px 18px}
.eyebrow{font-size:12px;font-weight:700;color:#0f766e}
.welcome h1{font-size:clamp(30px,4vw,46px);font-weight:900;line-height:1.65;margin:12px 0}
.welcome h1 span{color:#0f766e;text-decoration:underline;text-decoration-color:#d7ede2;text-decoration-thickness:7px;text-underline-offset:10px;text-decoration-skip-ink:none}
.welcome p{max-width:570px;color:#64748b;line-height:2.1;font-size:15px}
.welcome-aside{min-width:330px;display:flex;flex-direction:column;justify-content:center;align-items:center;gap:14px;border-right:1px solid #e2e8f0;padding:0 24px;color:#64748b;font-size:12px}
.welcome-aside strong{font-size:19px;color:#334155}
.calendar-mark{background:#eff8f4;border:1px solid #cde7dd;border-top:4px solid #27856b;border-radius:15px;padding:12px 26px;color:#226d5c;font-weight:900;font-size:18px;box-shadow:0 8px 24px #22735c0a}
.search-panel{border:1px solid #e2e8f0;background:#fff;border-radius:20px;padding:20px}
.search-panel label,.filter-panel label{display:block;font-size:12px;font-weight:700;color:#475569}
.search-row{display:flex;gap:10px;margin-top:10px}
input,select{border:1px solid #dce4e9;border-radius:12px;background:#fff;color:#1e293b;min-height:46px;padding:10px 14px;font:inherit;min-width:0}
input::placeholder{color:#8492a2}
.search-row input{flex:1}
.primary-button,.secondary-button{display:inline-flex;justify-content:center;align-items:center;gap:8px;min-height:44px;padding:10px 18px;border-radius:12px;font-size:13px;font-weight:700;text-align:center;transition:background .15s,border-color .15s}
.primary-button{background:linear-gradient(135deg,#167e70,#0f6c68);color:#fff;border:1px solid #0f766e;box-shadow:0 3px 8px #0f766e14}
.primary-button:hover{background:#115e59}
.secondary-button{background:#fff;border:1px solid #dce5e8;color:#475569}
.secondary-button:hover{background:#f0f7f5;border-color:#8abcb1}
button{cursor:pointer}
button:disabled{opacity:.55;cursor:wait}
.text-link{color:#0f766e;font-size:12px;font-weight:700;padding:6px}
.section-heading{display:flex;align-items:center;justify-content:space-between;gap:14px;margin-bottom:18px}
.section-heading h2{font-size:20px;font-weight:800;display:flex;align-items:center;gap:10px}
.section-heading p{color:#64748b;font-size:12px;margin-top:5px}
.count-badge{padding:4px 11px;border:1px solid #e2e8f0;border-radius:20px;color:#64748b;font-size:11px;white-space:nowrap;background:#fff}
.today-dot,.status-dot{display:inline-block;width:8px;height:8px;background:#15936f;border-radius:50%}
.today-dot{box-shadow:0 0 0 5px #e3f4ec}
.competition-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:18px}
.competition-card{display:flex;flex-direction:column;background:linear-gradient(160deg,#f7faff,#fff 35%);border:1px solid #e2e8f0;border-radius:20px;padding:24px;box-shadow:0 4px 16px #243c5406;transition:box-shadow .2s,border-color .2s}
.competition-card:hover{border-color:#a8cfc4;box-shadow:0 8px 24px #182c3909}
.today-card{border:2px solid #69b39e;background:radial-gradient(ellipse at top left,#e4efff80,transparent 50%),linear-gradient(160deg,#e9f7ef 0%,#fff 70%);box-shadow:0 6px 22px #16624b0d}
.card-top{display:flex;align-items:center;justify-content:space-between;gap:12px}
.event-kind{font-size:11px;color:#64748b}
.date-badge{flex-shrink:0;background:#f1f5f9;color:#64748b;padding:4px 11px;border-radius:8px;font-size:11px;font-weight:700}
.today-badge{background:#d8f0e3;color:#146447}
.competition-card h3{font-size:19px;font-weight:800;line-height:1.9;margin:18px 0 10px}
.today-card h3{font-size:22px;color:#154c3f}
.event-date{font-size:13px;color:#475569}
.event-tags{display:flex;flex-wrap:wrap;gap:6px;margin-top:14px}
.event-tags span{font-size:11px;border-radius:7px;background:#f6f8fa;padding:4px 8px;color:#64748b}
.event-tags span:first-child{background:#edf3ff;color:#46658d}
.event-tags span:nth-child(2){background:#f3effb;color:#77618e}
.event-tags span:nth-child(3){background:#eaf5f2;color:#3e7468}
.organizer{font-size:11px;color:#64748b;margin:14px 0 0}
.card-actions{display:flex;gap:8px;padding-top:22px;margin-top:auto}
.card-actions a{flex:1;padding-inline:8px;font-size:12px}
.empty-state{text-align:center;padding:36px 20px;border:1px dashed #d7e0e6;border-radius:16px;background:white;color:#64748b}
.empty-state strong{color:#334155}
.empty-state p{margin:8px 0 16px;font-size:13px}
.load-more{text-align:center}
.event-heading{background:radial-gradient(ellipse at top left,#eef7fc,transparent 65%),#fff;border:1px solid #e2e8f0;border-radius:24px;padding:28px;box-shadow:0 5px 20px #253e4e05}
.event-today{border-top:4px solid #27856b}
.event-heading h1{font-size:clamp(23px,3vw,32px);font-weight:900;margin:12px 0}
.event-heading>p{color:#64748b;font-size:13px}
.event-summary{display:flex;justify-content:space-between;align-items:center;gap:18px;flex-wrap:wrap;margin-top:24px;padding-top:20px;border-top:1px solid #edf1f4}
.event-stats{display:flex;gap:24px;color:#64748b;font-size:12px}
.event-stats b{font-size:20px;color:#334155;margin-left:5px}
.event-heading .update-status{margin-top:18px;font-size:11px;color:#52726a;display:flex;align-items:center;gap:7px}
.event-heading .connection-error{color:#be123c}
.connection-error .status-dot{background:#be123c}
.competition-tabs{display:grid;grid-template-columns:repeat(4,1fr);gap:8px;background:#fff;border:1px solid #e2e8f0;padding:8px;border-radius:18px}
.competition-tabs button{--tab-tint:#eaf5f1;--tab-color:#0f655d;--tab-accent:#188574;text-align:right;padding:13px 18px;border-radius:12px;color:#64748b;font-weight:700;font-size:14px;min-height:64px;transition:background .15s,color .15s}
.competition-tabs button:nth-child(2){--tab-tint:#edf4ff;--tab-color:#355b8d;--tab-accent:#648dc2}
.competition-tabs button:nth-child(3){--tab-tint:#eef4ff;--tab-color:#355b8d;--tab-accent:#648dc2}
.competition-tabs button:nth-child(4){--tab-tint:#f4effa;--tab-color:#70578e;--tab-accent:#a28abd}
.competition-tabs button span{display:block;font-size:10px;font-weight:400;margin-top:4px}
.competition-tabs .selected{color:var(--tab-color);background:var(--tab-tint);box-shadow:inset 0 -3px var(--tab-accent)}
.competition-tabs button:hover{background:var(--tab-tint);color:var(--tab-color)}
.filter-panel{display:flex;align-items:end;flex-wrap:wrap;gap:14px;padding:20px;background:#fff;border:1px solid #e2e8f0;border-radius:18px}
.filter-panel label{display:flex;flex-direction:column;gap:7px}
.person-search{flex:1;min-width:200px}
.filter-panel select{min-width:150px}
.results-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:16px}
.result-card{background:#fff;border:1px solid #e2e8f0;border-radius:18px;padding:18px;box-shadow:0 4px 16px #263d5405}
.ongoing-card{border-color:#6db79f}
.result-card header{display:flex;justify-content:space-between;align-items:center}
.result-card header strong{font-size:13px}
.match-status{font-size:10px;padding:4px 9px;border-radius:7px;background:#f1f5f9;color:#64748b}
.match-status.ongoing{background:#e3f6ec;color:#16654a}
.match-status.completed{background:#eff4f7;color:#475569}
.match-meta{font-size:11px;color:#64748b;margin:9px 0 18px}
.athlete-row{display:flex;align-items:center;gap:10px;margin-top:8px;padding:12px 9px;background:#f7faff;border-radius:10px}
.athlete-row.red{background:#fff7f8}
.athlete-row>div{flex:1;min-width:0}
.athlete-row strong{font-size:13px;overflow-wrap:anywhere}
.athlete-row small{display:block;font-size:10px;color:#64748b;margin-top:3px}
.corner-dot{width:4px;align-self:stretch;border-radius:4px;background:#3873d2}
.red .corner-dot{background:#dc526d}
.winner-label{font-size:10px;color:#167351;white-space:nowrap}
.result-card footer{display:flex;justify-content:space-between;gap:10px;border-top:1px solid #eef2f5;margin-top:16px;padding-top:12px;font-size:11px;color:#64748b}
.result-card footer strong{color:#334155}
.ranking-section{background:white;border:1px solid #e2e8f0;border-radius:20px;overflow:hidden}
.ranking-section>.section-heading{padding:22px 22px 0}
.table-scroll{overflow-x:auto}
table{width:100%;border-collapse:collapse;white-space:nowrap;text-align:right}
th{font-size:11px;color:#64748b;background:#f8fafb;font-weight:500}
th,td{padding:16px 18px;border-bottom:1px solid #edf1f4}
td{font-size:13px}
.ranking-name{font-weight:700}
.points{font-weight:900;color:#0f766e;font-size:16px}
.rank-number{display:inline-grid;place-items:center;width:32px;height:32px;border-radius:10px;background:#f4f6f8;font-weight:700}
.top-rank{color:#315e82;background:linear-gradient(135deg,#eaf4fc,#dcecf9);box-shadow:inset 0 0 0 1px #c5ddee}
.scoring-help{padding:18px 22px;font-size:12px;color:#64748b}
.scoring-help summary{cursor:pointer;color:#475569;font-weight:700}
.scoring-help p{padding-top:12px;line-height:2}
.error-message{background:#fff1f2;border:1px solid #fecdd3;border-radius:14px;padding:18px;color:#be123c}
.loading-message{text-align:center;color:#64748b;padding:24px}
.site-footer{display:flex;justify-content:space-between;gap:16px;border-top:1px solid #e2e8f0;padding-block:24px;color:#94a3b8;font-size:11px}
.public-hub :is(a,button,input,select,summary,[tabindex]):focus-visible{outline:3px solid #40a990;outline-offset:3px}
@media(max-width:1000px){.competition-grid,.results-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
.welcome-aside{min-width:210px;padding-inline:24px}}
@media(max-width:640px){.page-width{padding-inline:16px}
.guide-cards{grid-template-columns:1fr;gap:10px}
.guide-cards article{padding:16px;align-items:center}
.guide-cards p{max-width:none}
.guide-cards h2{font-size:13px;margin-bottom:3px}
.bracket-art{width:190px;margin:auto;flex-basis:100%;padding-bottom:0}
.bracket-art svg{max-height:95px}
.today-date{font-size:11px;padding:8px 10px}
.competition-tabs .tab-icon{width:18px;height:18px;margin-left:5px}
.header-inner{min-height:76px}
.header-note{display:none}
.brand{font-size:15px}
.main-content{padding-top:20px;gap:24px}
.welcome{padding-top:4px;gap:12px;flex-direction:column}
.welcome h1{font-size:32px}
.welcome p{font-size:13px}
.welcome-aside{border:0;border-top:1px solid #e2e8f0;min-width:0;flex-direction:row;flex-wrap:wrap;padding:16px 0 0;justify-content:start;gap:10px}
.welcome-aside>span:not(.calendar-mark){display:none}
.welcome-aside strong{font-size:13px}
.calendar-mark{font-size:11px;padding:5px 12px;border-radius:8px;border-top-width:2px;box-shadow:none}
.welcome-aside .text-link{margin-right:auto;font-size:10px}
.search-panel{padding:16px}
.search-row .primary-button{padding-inline:16px}
.search-row input{font-size:12px}
.competition-grid,.results-grid{grid-template-columns:1fr}
.competition-card{padding:20px}
.competition-card h3{font-size:19px}
.today-card h3{font-size:21px}
.section-heading h2{font-size:18px}
.section-heading p{font-size:11px}
.count-badge{font-size:10px}
.event-heading{padding:20px}
.event-stats{gap:14px;flex-wrap:wrap}
.event-stats b{font-size:17px}
.event-summary>.secondary-button{width:100%}
.competition-tabs{grid-template-columns:repeat(2,1fr)}
.competition-tabs button{font-size:12px;padding:12px;min-height:62px}
.filter-panel{padding:16px;gap:12px}
.person-search{flex-basis:100%}
.filter-panel select{min-width:160px}
.site-footer{font-size:10px;flex-wrap:wrap}
.result-card footer{font-size:12px}}
@media print{.site-header,.site-footer,.welcome,.competition-tabs,.filter-panel,.event-heading{display:none}
.public-hub{background:white}
.main-content{padding:0;width:100%}}

.event-heading .eyebrow,.event-kind{font-size:18px;font-weight:800;color:#176759}
@media(max-width:640px){
.main-content{gap:16px;padding-top:16px}
.event-heading{padding:16px}
.event-heading h1{font-size:25px;line-height:1.65;margin:8px 0}
.event-summary{margin-top:12px;padding-top:12px;gap:10px}
.event-summary>.secondary-button{width:auto;min-height:36px;font-size:11px;padding:6px 10px}
.event-heading .update-status{margin-top:10px}
.competition-tabs button span{display:none}
.competition-tabs button{min-height:44px}
}
/* Public match center: a strong hierarchy from live action to detailed results. */
.public-hub{background:#eef3f8;color:#16243c}
.site-header{background:#fff;border-bottom:1px solid #dce4ef}.header-inner{min-height:76px}
.brand-mark{background:#0c2040;color:#6cf1d0;border:0;border-radius:13px}.brand{color:#102449}
.main-content{gap:24px;padding-top:24px}
.discovery-hero,.event-heading{position:relative;overflow:hidden;background:radial-gradient(ellipse at 0 0,#174c70,transparent 65%),linear-gradient(125deg,#132c52,#09182f);color:#fff;border:1px solid #233e61;border-radius:24px;padding:32px;box-shadow:0 16px 40px #10244912}
.discovery-hero{display:flex;align-items:center;justify-content:space-between;gap:24px;padding:44px}
.discovery-hero h1{font-size:clamp(32px,5vw,56px);font-weight:950;line-height:1.45;margin:14px 0}.discovery-hero em{font-style:normal;color:#62eccb}
.discovery-hero p{color:#b9cce4;max-width:510px;font-size:14px;line-height:2}
.discovery-hero .eyebrow,.event-heading .eyebrow{color:#6ce8ce;font-size:13px;letter-spacing:.2px}
.discovery-mark{display:flex;flex-direction:column;align-items:center;gap:10px;color:#83b3d5;padding:24px}.discovery-mark svg{width:120px;height:120px;stroke-width:1;color:#62eccb}.discovery-mark span{font-size:12px;letter-spacing:5px}.discovery-mark b{font-size:20px;letter-spacing:3px;color:#fff}
.event-heading h1{font-size:clamp(26px,3.5vw,40px);line-height:1.6;margin:16px 0 8px;color:#fff}.event-heading>p{color:#bdd0e8}
.event-heading .date-badge{background:#ffffff12;color:#d2e5f8;border:1px solid #ffffff24}.event-heading .today-badge{background:#2ee1b321;color:#7effda;border-color:#32dbad55}
.event-summary{border-color:#ffffff20;align-items:center;margin-top:24px;padding-top:24px}.event-stats{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:32px;flex:1;color:#b7cce5}.event-stats>div{display:flex;flex-direction:column;gap:5px}.event-stats span{font-size:12px}.event-stats b{font-size:34px;line-height:1.3;color:#fff;margin:0;direction:rtl}.event-stats small{font-size:11px;color:#a8bfd9;font-weight:400}.event-stats b small{font-size:17px}.event-stats .stat-live b{color:#64f1cb}.stat-live>span:before{content:'';display:inline-block;width:7px;height:7px;border-radius:50%;background:#64f1cb;margin-left:7px;box-shadow:0 0 0 4px #64f1cb18}
.event-summary>.secondary-button{background:#ffffff0d;border-color:#ffffff30;color:#e1eeff}.event-summary>.secondary-button:hover{background:#ffffff20}
.event-progress{margin-top:24px}.event-progress>div{display:flex;justify-content:space-between;font-size:11px;color:#b7cce5;margin-bottom:7px}.event-progress b{color:#65edcc}.event-progress progress{display:block;width:100%;height:5px;border:0;border-radius:5px;overflow:hidden;background:#ffffff16;accent-color:#44dfb9}.event-progress progress::-webkit-progress-bar{background:#ffffff16}.event-progress progress::-webkit-progress-value{background:#44dfb9}.event-progress progress::-moz-progress-bar{background:#44dfb9}
.event-heading .update-status{color:#a7c7d2;font-size:11px;margin-top:16px}.event-heading .connection-error{color:#ffb6c1}
.competition-tabs{position:sticky;top:8px;z-index:30;border-color:#d8e3ee;box-shadow:0 6px 24px #0d234512;border-radius:16px;padding:6px;gap:6px}
.competition-tabs button{min-height:66px;color:#52657e;border-radius:11px}.competition-tabs .selected,.competition-tabs .selected:hover{background:#102a4e;color:white;box-shadow:inset 0 -3px #38dfb6}.competition-tabs button span{color:#7a8da6}.competition-tabs .selected span{color:#b7d1ea}
.filter-panel{border-radius:16px;border-color:#dce5ef;box-shadow:0 3px 12px #16304c04;padding:18px}.filter-panel input{background:#f8fafc}
.result-filters{display:flex;flex-wrap:wrap;gap:8px;margin:24px 0 20px}.result-filters button{display:flex;align-items:center;gap:8px;min-height:42px;padding:8px 15px;border:1px solid #d8e2ec;border-radius:24px;background:white;color:#536780;font-size:12px;font-weight:700}.result-filters button[aria-pressed=true]{background:#173657;color:white;border-color:#173657}.live-count{display:inline-grid;place-items:center;min-width:22px;height:22px;border-radius:50%;background:#13b992;color:white;font-size:11px}
.results-section>.section-heading{margin-top:8px}.section-heading h2{color:#10284b;font-size:21px}.count-badge{background:#e1eaf4;color:#36577a;border:0;font-weight:700}
.result-card{padding:18px;border-color:#dbe4ee;border-top:3px solid #b7c9dc;border-radius:16px;box-shadow:0 5px 16px #203d5906}.result-card header strong{font-size:16px;color:#17385c}.ongoing-card{border-color:#40bda0;border-top-color:#13ab85;box-shadow:0 5px 20px #16a08512}.match-status.ongoing{background:#087f64;color:#fff}.match-status.completed{background:#e9eef8;color:#3e5c87}.match-status{font-size:10px;font-weight:700}.match-meta{margin-bottom:12px}
.athlete-row{background:#edf4ff;border-right:3px solid #4389e6;min-height:64px}.athlete-row.red{background:#fff0f3;border-right-color:#ef5a79}.athlete-row.is-winner{box-shadow:inset 0 0 0 1px #2ca98255}.corner-dot{display:none}.athlete-row strong{font-size:14px}.winner-label{background:#d1f4e4;color:#076a48;padding:4px 7px;border-radius:6px;font-weight:800}.result-card footer strong{color:#173c67;font-size:14px}
.ranking-section{border-color:#d8e3ed;box-shadow:0 6px 22px #17385c06}.ranking-section th{background:#102a4e;color:#c4d7ed;font-weight:700}.ranking-section tbody tr:nth-child(even){background:#f7faff}.ranking-section tbody tr:hover{background:#edf7f4}.top-rank{background:#ddf5ed;color:#10654f;box-shadow:inset 0 0 0 1px #a5e2cd}.points{color:#087e63;font-size:19px}
.today-card{border:1px solid #d5e3ee;border-top:4px solid #11a783;background:white}.today-card h3{color:#102a4e;font-size:23px}.competition-card{box-shadow:0 6px 24px #10244908}.competition-card:hover{transform:translateY(-2px);border-color:#37b99a}.primary-button{background:#0b8069;border-color:#0b8069}.search-panel.search-row{margin:0;align-items:center}.search-panel>svg{color:#68829c;flex-shrink:0}.search-panel input{border:0;background:#f6f9fc;min-width:0}.event-kind{font-size:14px;color:#1b6c60}.card-shortcuts a{font-size:12px}
@media(max-width:800px){.event-stats{gap:16px}.event-summary{align-items:start}.event-summary>.secondary-button{font-size:11px}.discovery-mark{display:none}}
@media(max-width:640px){.main-content{gap:16px;padding-top:16px}.page-width{padding-inline:12px}.event-heading,.discovery-hero{padding:22px 18px;border-radius:18px}.event-heading h1{font-size:27px}.event-heading .eyebrow{font-size:11px}.event-stats{width:100%;flex-basis:100%;gap:10px}.event-stats b{font-size:28px}.event-stats span{font-size:10px}.event-stats small{font-size:9px}.event-stats b small{font-size:13px}.event-summary{margin-top:18px;padding-top:18px;gap:18px}.event-progress{margin-top:18px}.event-heading .update-status{font-size:10px}.competition-tabs{top:4px;grid-template-columns:repeat(4,minmax(0,1fr));gap:2px;padding:5px;border-radius:13px}.competition-tabs button{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:6px;text-align:center;padding:9px 2px;font-size:10px;min-height:62px}.competition-tabs .tab-icon{margin:0;width:21px;height:21px}.competition-tabs button span{display:none}.result-filters{gap:6px;margin-top:18px}.result-filters button{padding:7px 11px;font-size:11px}.filter-panel{padding:14px}.filter-panel label,.filter-panel select{min-width:0}.filter-panel label:not(.person-search){flex:1}.search-panel.search-row{padding:10px;gap:5px}.search-panel>svg{display:none}.search-panel .primary-button{padding-inline:12px}.search-panel input{font-size:12px;padding-inline:10px}.discovery-hero h1{font-size:36px}.discovery-hero p{font-size:12px}.result-card{padding:16px}}
@media(prefers-reduced-motion:reduce){.competition-card{transition:none}.competition-card:hover{transform:none}}
.compact-event{padding:22px 26px}.compact-event h1{font-size:clamp(22px,3vw,30px);margin:8px 0}.compact-event .update-status{margin-top:12px}.event-inline-stats{display:flex;flex-wrap:wrap;gap:12px 24px;margin-top:16px;padding-top:14px;border-top:1px solid #ffffff20;color:#c4d7ec;font-size:12px}.event-inline-stats b{color:#75f0d1}.event-inline-stats a{margin-inline-start:auto;color:#c4d7ec;text-decoration:underline;text-underline-offset:4px}.simple-tabs button{min-height:48px}.games-toolbar{display:flex;align-items:center;justify-content:space-between;gap:14px}.games-toolbar h2,.my-game-summary h2{font-size:19px;font-weight:900;color:#173451}.games-toolbar p{font-size:12px;color:#64748b;margin-top:5px}.games-toolbar label{display:flex;align-items:center;gap:8px;font-size:12px}.games-toolbar select{min-width:120px;background:#fff}.results-count{font-size:12px;color:#60758b;margin:0 0 12px}.results-section .result-filters{margin:16px 0 12px}.my-game-summary{display:flex;align-items:center;justify-content:space-between;gap:16px;background:#e3f5ed;border:1px solid #a8d9c5;border-radius:14px;padding:20px;margin-bottom:24px}.my-game-summary small{color:#35745e;font-size:12px}.my-game-summary h2{margin:6px 0}.my-game-summary p{font-size:13px;line-height:2;color:#355e54}.my-game-summary button{flex-shrink:0}.results-section .load-more{margin-top:20px}
@media(max-width:640px){.compact-event{padding:18px}.compact-event h1{font-size:23px}.event-inline-stats{font-size:10px;gap:8px 14px}.event-inline-stats a{margin-inline-start:0}.simple-tabs button{font-size:10px;min-height:60px}.games-toolbar{align-items:start;flex-wrap:wrap}.games-toolbar h2{font-size:18px}.games-toolbar p{font-size:11px}.games-toolbar label{width:100%;justify-content:space-between}.games-toolbar select{flex:1}.my-game-summary{padding:16px;flex-direction:column;align-items:stretch}.my-game-summary h2{font-size:17px}.results-grid{gap:12px}}
.results-grid.player-games{grid-template-columns:repeat(auto-fit,minmax(min(100%,320px),1fr));max-width:860px}
</style>
