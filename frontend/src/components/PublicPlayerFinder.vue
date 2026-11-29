<script setup lang="ts">
import { computed, ref } from 'vue'
import { normalizeText } from '../utils/athleteImport'
const props = defineProps<{ athletes: { id: string; name: string; club: string; weightCategory: string }[]; selectedId: string }>()
const emit = defineEmits<{ select: [id: string] }>()
const query = ref('')
const selected = computed(() => props.athletes.find(a => a.id === props.selectedId))
const found = computed(() => props.athletes.filter(a => normalizeText(`${a.name} ${a.club}`).includes(normalizeText(query.value.trim()))))
function choose(id: string) { emit('select', id); query.value = '' }
</script>
<template>
  <section class="player-finder" aria-label="پیدا کردن بازیکن">
    <template v-if="selected">
      <div class="selected-player"><span class="player-avatar" aria-hidden="true">✓</span><div><small>بازیکن انتخاب‌شده</small><h2>{{ selected.name }}</h2><p>{{ selected.club || 'باشگاه ثبت نشده' }} · وزن <b dir="ltr">{{ selected.weightCategory }}</b></p></div><button @click="choose('')">تغییر بازیکن</button></div>
      <p class="selection-note">بازی‌ها و جدول با انتخاب شما نمایش داده می‌شوند.</p>
    </template>
    <template v-else>
      <label for="find-my-player">بازی من کجاست؟</label>
      <p id="player-search-help">نام خودتان را پیدا و انتخاب کنید تا بازی، حریف و زمین شما مشخص شود.</p>
      <input id="find-my-player" v-model="query" type="search" autocomplete="off" placeholder="نام بازیکن یا باشگاه…" aria-describedby="player-search-help" />
      <div v-if="query.trim()" class="player-options">
        <p role="status">{{ found.length.toLocaleString('fa-IR') }} بازیکن پیدا شد{{ found.length > 8 ? '؛ برای نتیجهٔ دقیق‌تر نام کامل را بنویسید.' : '' }}</p>
        <button v-for="a in found.slice(0, 8)" :key="a.id" @click="choose(a.id)"><span><strong>{{ a.name }}</strong><small>{{ a.club || 'باشگاه ثبت نشده' }} · وزن <b dir="ltr">{{ a.weightCategory }}</b></small></span><span class="select-label">انتخاب ←</span></button>
        <span v-if="!found.length">املای نام یا نام باشگاه را امتحان کنید.</span>
      </div>
    </template>
  </section>
</template>
<style scoped>
.player-finder{padding:22px;background:white;border:1px solid #bdd9dd;border-right:5px solid #12a581;border-radius:16px;color:#173451}.player-finder label{display:block;font-size:22px;font-weight:900}.player-finder p{font-size:12px;color:#62778b;margin:5px 0 12px}.player-finder input{width:100%;min-height:50px;border:1px solid #bacbd8;border-radius:10px;background:#f7fafc;padding:12px;font:inherit;font-size:15px}.player-options{display:grid;gap:6px;margin-top:12px}.player-options button{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px;text-align:right;border:1px solid #dce5ed;border-radius:10px;background:#fff;cursor:pointer}.player-options button:hover{background:#edf8f4;border-color:#1a9f7d}.player-options strong,.player-options small{display:block}.player-options small{color:#64748b;font-size:11px;margin-top:4px}.select-label{color:#08745b;font-size:12px;white-space:nowrap}.selected-player{display:flex;align-items:center;gap:12px}.selected-player>div{flex:1;min-width:0}.selected-player small{font-size:11px;color:#64748b}.selected-player h2{font-size:20px;font-weight:900;overflow-wrap:anywhere}.selected-player p{margin:3px 0 0}.selected-player button{padding:10px;border:1px solid #cbd5e1;border-radius:9px;font-size:12px;cursor:pointer;flex-shrink:0}.player-avatar{display:grid;place-items:center;width:40px;height:40px;background:#dcf6ea;border-radius:50%;color:#08745b}.player-finder .selection-note{margin:12px 0 0;font-size:11px}button:focus-visible,input:focus-visible{outline:3px solid #22a88b;outline-offset:2px}@media(max-width:640px){.player-finder{padding:16px}.player-avatar{display:none}.selected-player h2{font-size:17px}.player-finder label{font-size:20px}}
</style>
