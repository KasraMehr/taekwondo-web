<script setup lang="ts">
import { ref } from 'vue'

const tilt = ref({ x: -9, y: 13 })
function move(event: MouseEvent) {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  tilt.value = {
    x: -9 + ((event.clientY - box.top) / box.height - .5) * -12,
    y: 13 + ((event.clientX - box.left) / box.width - .5) * 18,
  }
}
function reset() { tilt.value = { x: -9, y: 13 } }
</script>

<template>
  <div class="landing" dir="rtl">
    <header class="landing-nav wrap">
      <a class="identity" href="/" aria-label="صفحهٔ اصلی سامانهٔ تکواندو"><span class="identity-mark">T<span>K</span>D</span><span>تکواندو هاب<small>همراه مسابقه، کنار زمین</small></span></a>
      <nav aria-label="پیوندهای اصلی"><a href="#features">امکانات</a><a href="/competitions">مسابقات</a><a class="nav-login" href="/login">ورود برگزارکننده</a></nav>
    </header>

    <main>
      <section class="hero wrap" aria-labelledby="hero-title">
        <div class="hero-copy">
          <span class="eyebrow"><span class="live-dot"></span> جای همهٔ لحظه‌های مسابقه</span>
          <h1 id="hero-title">از اولین مبارزه<br>تا <em>آخرین مدال</em><span class="period">.</span></h1>
          <p>جدول مسابقه، بازی‌های روی زمین، نتیجه‌های لحظه‌ای و رتبه‌بندی بازیکنان و تیم‌ها را یک‌جا ببینید. مسابقات گذشته هم برای مرور نتیجه‌ها در آرشیو می‌مانند.</p>
          <div class="hero-actions"><a class="primary-action" href="/competitions">دیدن مسابقات</a><a class="quiet-action" href="#features">آشنایی با سامانه</a></div>
          <div class="hero-footnote"><span class="foot-line"></span> برای تماشا نیازی به ورود ندارید</div>
        </div>

        <div class="scene" aria-label="نمای سه‌بعدی نمادین از زمین و کارت‌های مسابقه" @mousemove="move" @mouseleave="reset">
          <div class="scene-glow"></div>
          <div class="scene-object" :style="{ transform: `rotateX(${tilt.x}deg) rotateY(${tilt.y}deg)` }" aria-hidden="true">
            <div class="scene-shadow"></div>
            <div class="stage-floor"><div class="stage-ring"></div><span class="floor-word">TKD</span></div>
            <div class="floating-card card-back"><span class="card-kicker">جدول مسابقه</span><div class="bracket-lines"><i></i><i></i><i></i><i></i></div><strong>مسیر تا فینال</strong></div>
            <div class="floating-card card-front"><div class="card-head"><span><i></i> روی زمین</span><b>A22</b></div><div class="fighter-row blue"><span class="fighter-dot"></span><span class="fighter-lines"><i></i><i></i></span><b>۰۴</b></div><div class="fighter-row red"><span class="fighter-dot"></span><span class="fighter-lines"><i></i><i></i></span><b>۰۳</b></div><div class="card-bottom"><span>راند دوم</span><span>امتیاز زنده</span></div></div>
            <div class="medal-token"><span>★</span></div>
            <div class="tiny-chip">رتبه‌بندی تیم‌ها <b>↗</b></div>
          </div>
          <span class="scene-caption">یک نگاه، تمام جریان مسابقه</span>
        </div>
      </section>

      <section id="features" class="features wrap" aria-labelledby="features-title">
        <div class="section-intro"><span class="overline">برای تماشاگر، مربی و خانواده</span><h2 id="features-title">هر چیزی که کنار زمین دنبالش می‌گردید.</h2><p>از پیدا کردن بازی یک بازیکن تا مرور نتیجهٔ هفته‌های قبل، مسیر کوتاه و روشن است.</p></div>
        <div class="feature-grid">
          <article class="feature-card"><span class="feature-icon icon-bracket" aria-hidden="true">⌗</span><h3>جدول و مسیر بازی‌ها</h3><p>بازیکن را پیدا کنید و مسیر او را در جدول، حریف‌ها و شمارهٔ بازی‌ها دنبال کنید.</p><span class="feature-index">۰۱</span></article>
          <article class="feature-card"><span class="feature-icon icon-live" aria-hidden="true">◉</span><h3>نتیجهٔ لحظه‌ای</h3><p>بازی‌های در حال برگزاری هر زمین و امتیاز راند را هنگام ثبت شدن ببینید.</p><span class="feature-index">۰۲</span></article>
          <article class="feature-card"><span class="feature-icon icon-rank" aria-hidden="true">▥</span><h3>رتبه و مدال‌ها</h3><p>جایگاه بازیکنان و تیم‌ها را همراه با امتیاز، برد و مدال مرور کنید.</p><span class="feature-index">۰۳</span></article>
          <article class="feature-card"><span class="feature-icon icon-archive" aria-hidden="true">◷</span><h3>آرشیو مسابقات</h3><p>بعد از پایان مسابقه هم جدول و نتیجه‌ها برای مراجعهٔ دوباره در دسترس می‌مانند.</p><span class="feature-index">۰۴</span></article>
        </div>
      </section>

      <section class="journey wrap"><div class="journey-copy"><span class="overline">از همین‌جا شروع کنید</span><h2>مسابقه‌تان را پیدا کنید.</h2><p>در فهرست عمومی، نام مسابقه یا لیگ را جستجو کنید. مسابقات امروز در بالای صفحه و مسابقات برگزارشده در آرشیو قرار دارند.</p><a class="primary-action" href="/competitions">رفتن به مسابقات</a></div><div class="journey-steps" aria-label="مراحل مشاهدهٔ مسابقه"><div><b>۱</b><span>مسابقه را انتخاب کنید</span></div><div><b>۲</b><span>بازیکن یا وزن را پیدا کنید</span></div><div><b>۳</b><span>جدول و نتایج را ببینید</span></div></div></section>
    </main>
    <footer class="landing-footer wrap"><span>تکواندو هاب</span><p>مسابقه برای همه، روشن‌تر و نزدیک‌تر.</p><a href="/login">پنل برگزارکننده</a></footer>
  </div>
</template>

<style scoped>
.landing{--ink:#122a3a;--teal:#087f71;--muted:#607787;color:var(--ink);background:radial-gradient(circle at 75% 4%,#d8fbf2 0,transparent 28%),radial-gradient(circle at 5% 38%,#e9f4ff 0,transparent 26%),#f7fafb;min-height:100vh;overflow:hidden}
.wrap{width:min(1200px,calc(100% - 48px));margin-inline:auto}
.landing-nav{height:94px;display:flex;align-items:center;justify-content:space-between;gap:24px}
.identity{display:flex;align-items:center;gap:13px;font-size:17px;font-weight:900;color:var(--ink);text-decoration:none}
.identity small{display:block;color:#718793;font-size:11px;font-weight:500;line-height:1.9}
.identity-mark{width:49px;height:49px;display:flex;align-items:center;justify-content:center;flex-shrink:0;border:1px solid #b6dfd8;border-radius:15px;background:#fff;box-shadow:0 10px 24px #0e897c16;font-size:16px;letter-spacing:-.08em;direction:ltr;white-space:nowrap}
.identity-mark span{color:#0fa88e}
.landing-nav nav{display:flex;align-items:center;gap:30px}
.landing-nav nav a{color:#496373;text-decoration:none;font-size:14px;font-weight:700}
.landing-nav nav a:hover,.quiet-action:hover{color:#07846e}
.landing-nav .nav-login{border:1px solid #c8dcd9;border-radius:11px;padding:12px 17px;color:#0b5d54;background:#ffffffa8}
.hero{min-height:650px;display:grid;grid-template-columns:1fr 1.05fr;align-items:center;gap:30px;padding-block:42px 85px}
.hero-copy{position:relative;z-index:2}
.eyebrow,.overline{color:#087d6c;font-size:13px;font-weight:800;letter-spacing:.01em}
.eyebrow{display:inline-flex;align-items:center;gap:10px;padding:9px 13px;border:1px solid #c9e8df;border-radius:100px;background:#f1fcf8}
.live-dot{height:8px;width:8px;border-radius:50%;background:#12b99a;box-shadow:0 0 0 4px #12b99a22}
.hero h1{font-size:clamp(48px,5.3vw,82px);font-weight:900;line-height:1.23;letter-spacing:-.045em;margin:28px 0 20px}
.hero h1 em{font-style:normal;color:#0a9b82}
.period{color:#ee6671}
.hero-copy>p{max-width:530px;font-size:18px;line-height:2;color:#536d7b}
.hero-actions{display:flex;align-items:center;gap:25px;margin-top:34px}
.primary-action{display:inline-flex;align-items:center;justify-content:center;gap:28px;min-height:58px;padding:0 24px;border-radius:15px;background:#087f71;color:white;text-decoration:none;font-size:16px;font-weight:800;box-shadow:0 13px 30px #078a7740;transition:transform .2s,box-shadow .2s}
.primary-action:hover{transform:translateY(-3px);box-shadow:0 18px 34px #078a7750}
.primary-action span{font-size:21px}
.quiet-action{font-size:15px;font-weight:700;color:#466575;text-decoration:none}
.hero-footnote{display:flex;align-items:center;gap:12px;margin-top:37px;color:#8296a0;font-size:13px}
.foot-line{height:1px;width:30px;background:#9fc6c0}
.scene{height:560px;position:relative;perspective:1000px;display:grid;place-items:center}
.scene-glow{position:absolute;width:480px;height:400px;border-radius:50%;background:radial-gradient(ellipse,#b5e9dd 0,#e5f6f7 50%,transparent 73%);filter:blur(16px)}
.scene-object{height:460px;width:520px;position:relative;transform-style:preserve-3d;transition:transform .25s ease-out}
.stage-floor{position:absolute;width:480px;height:330px;top:125px;left:25px;border:2px solid #83c9bb;border-radius:32px;background:linear-gradient(145deg,#f9fffd,#d6f1e8);box-shadow:0 22px 0 #a9d8cb,0 45px 60px #257b6b32;transform:rotateX(63deg) translateZ(-45px);display:grid;place-items:center}
.stage-floor:before,.stage-floor:after{content:'';position:absolute;inset:23px;border:2px solid #9ed5c8;border-radius:23px}
.stage-floor:after{inset:72px 93px;border-color:#a9dacc;border-radius:50%}
.stage-ring{width:110px;height:110px;border:3px solid #98d7c6;border-radius:50%}
.floor-word{position:absolute;bottom:22px;font-size:18px;font-weight:900;letter-spacing:.25em;color:#9ccfc4;direction:ltr}
.scene-shadow{position:absolute;inset:135px 30px 20px;border-radius:50%;background:#226b5c29;filter:blur(30px);transform:translateZ(-70px)}
.floating-card{position:absolute;background:#fff;border:1px solid #d5e7e8;border-radius:22px;box-shadow:0 24px 50px #193e4b26,0 6px 0 #c9e0df;transform-style:preserve-3d}
.card-front{width:285px;min-height:248px;top:75px;left:65px;padding:19px;transform:translateZ(110px) rotate(-5deg)}
.card-head{display:flex;align-items:center;justify-content:space-between;padding-bottom:15px;border-bottom:1px solid #e8f0f1}
.card-head span{font-size:13px;font-weight:800;color:#226d62}
.card-head i{display:inline-block;width:7px;height:7px;border-radius:50%;background:#12b99a;margin-left:5px}
.card-head b{font-size:25px;color:#173c50;direction:ltr}
.fighter-row{height:52px;margin-top:10px;border-radius:11px;display:flex;align-items:center;gap:12px;padding:0 12px}
.fighter-row.blue{background:#e8f2ff;color:#1760b5}
.fighter-row.red{background:#fff0f2;color:#ce3b5c}
.fighter-dot{width:18px;height:18px;border-radius:50%;background:currentColor;opacity:.65}
.fighter-lines{flex:1;display:grid;gap:5px}
.fighter-lines i{height:6px;border-radius:9px;background:currentColor;opacity:.22}
.fighter-lines i:last-child{width:58%}
.fighter-row b{font-size:25px}
.card-bottom{display:flex;justify-content:space-between;margin-top:14px;font-size:12px;font-weight:700;color:#77919a}
.card-back{width:235px;height:210px;top:48px;left:275px;padding:19px;transform:translateZ(18px) rotate(12deg);background:#143c4b;color:white;border-color:#306479}
.card-kicker{font-size:12px;color:#7ce6d0}
.bracket-lines{display:grid;grid-template-columns:1fr 1fr;gap:12px 20px;margin-top:22px}
.bracket-lines i{height:21px;border-radius:5px;background:#266273;border-left:3px solid #4acbb7}
.card-back strong{display:block;margin-top:16px;font-size:13px}
.medal-token{position:absolute;top:285px;left:335px;width:86px;height:86px;border:8px solid #b4e8d9;border-radius:50%;background:#e8fff5;display:grid;place-items:center;box-shadow:0 10px 0 #83c7b1,0 18px 25px #164c4c33;transform:translateZ(85px) rotate(-17deg)}
.medal-token span{font-size:41px;color:#179b7c}
.tiny-chip{position:absolute;top:340px;left:52px;padding:12px 15px;border-radius:12px;background:#fff;box-shadow:0 12px 30px #14516d25;transform:translateZ(78px) rotate(6deg);font-size:12px;font-weight:800}
.tiny-chip b{color:#16a78c;margin-right:8px}
.scene-caption{position:absolute;bottom:3px;color:#779ba0;font-size:13px;font-weight:700}
.features{padding-block:58px 98px}
.section-intro{max-width:730px}
.section-intro h2,.journey h2{font-size:clamp(32px,3.2vw,48px);line-height:1.4;margin:13px 0;font-weight:900;letter-spacing:-.03em}
.section-intro p,.journey p{font-size:16px;line-height:2;color:#5e7783}
.feature-grid{display:grid;grid-template-columns:repeat(4,1fr);gap:17px;margin-top:35px}
.feature-card{position:relative;min-height:252px;border:1px solid #dce8e9;border-radius:21px;background:#fff;padding:26px;box-shadow:0 12px 32px #18445509;transition:transform .2s,box-shadow .2s}
.feature-card:hover{transform:translateY(-7px);box-shadow:0 18px 35px #18445517}
.feature-icon{display:grid;place-items:center;width:50px;height:50px;border-radius:14px;background:#e6f8f1;color:#087f71;font-size:30px;font-weight:900}
.icon-live{background:#fff0f1;color:#e2576c}
.icon-rank{background:#eaf2ff;color:#4a82bd}
.icon-archive{background:#eff0fa;color:#7774b4}
.feature-card h3{margin:21px 0 8px;font-size:18px;font-weight:900}
.feature-card p{color:#647b87;font-size:14px;line-height:1.9}
.feature-index{position:absolute;left:24px;top:26px;color:#c5d6d7;font-weight:800;font-size:12px}
.journey{display:flex;align-items:center;justify-content:space-between;gap:50px;padding:58px 65px;margin-bottom:85px;border:1px solid #bce3d8;border-radius:30px;background:linear-gradient(120deg,#e7f8f2,#f4fbfc);box-shadow:0 20px 50px #17776012}
.journey-copy{max-width:580px}
.journey .primary-action{margin-top:24px}
.journey-steps{min-width:315px;display:grid;gap:15px}
.journey-steps div{display:flex;align-items:center;gap:15px;background:#fff;border:1px solid #d4ebe4;border-radius:14px;padding:13px 16px;font-weight:800;color:#2c5360}
.journey-steps b{display:grid;place-items:center;width:33px;height:33px;border-radius:9px;background:#e6f8f1;color:#0b9178}
.landing-footer{min-height:90px;border-top:1px solid #dbe8e9;display:flex;align-items:center;justify-content:space-between;color:#5d7782;font-size:13px}
.landing-footer>span{font-size:16px;font-weight:900;color:#193e4e}
.landing-footer a{color:#0b806d;font-weight:800;text-decoration:none}
@media(max-width:980px){.hero{grid-template-columns:1fr;gap:0;padding-top:45px}
.hero-copy{max-width:700px}
.scene{height:500px}
.feature-grid{grid-template-columns:repeat(2,1fr)}
.journey{padding:42px}
}
@media(max-width:640px){.wrap{width:min(100% - 32px,1200px)}
.landing-nav{height:76px}
.identity{font-size:14px}
.identity-mark{width:42px;height:42px}
.identity small{font-size:9px}
.landing-nav nav{gap:10px}
.landing-nav nav a:not(.nav-login){display:none}
.landing-nav .nav-login{padding:9px;font-size:11px}
.hero{padding-block:36px 48px;min-height:0}
.hero h1{font-size:clamp(43px,11vw,62px);margin-top:22px}
.hero-copy>p{font-size:16px;line-height:1.9}
.hero-actions{gap:18px;flex-wrap:wrap}
.primary-action{min-height:54px;font-size:14px;gap:18px}
.quiet-action{font-size:13px}
.hero-footnote{margin-top:25px}
.scene{height:355px;perspective:800px}
.scene-object{transform:scale(.62) rotateX(-9deg) rotateY(13deg)!important;transform-origin:center center}
.scene-caption{bottom:0}
.features{padding-block:30px 65px}
.section-intro h2,.journey h2{font-size:31px}
.feature-grid{grid-template-columns:1fr;gap:12px;margin-top:26px}
.feature-card{min-height:0;padding:20px}
.feature-card h3{margin:15px 0 5px}
.feature-card p{font-size:14px}
.journey{display:block;padding:28px 20px;border-radius:22px;margin-bottom:55px}
.journey-steps{min-width:0;margin-top:35px}
.landing-footer{gap:12px;flex-wrap:wrap;padding-block:24px}
.landing-footer p{order:3;flex:0 0 100%;margin:0}
}
@media(prefers-reduced-motion:reduce){.scene-object,.feature-card,.primary-action{transition:none!important}
}

@media (max-width:640px) {
  .scene { min-width:0; width:100%; overflow:hidden; }
  .scene-object { position:absolute; left:50%; top:50%; margin-left:-260px; margin-top:-230px; }
  .scene-caption { bottom:0; z-index:2; padding:4px 10px; border-radius:20px; background:#f7fafbcc; }
}
</style>
