<script setup lang="ts">
definePageMeta({ layout: false })

useHead({
  title: 'Console',
  meta: [
    { name: 'robots', content: 'noindex, nofollow' },
    { name: 'description', content: 'Service terminal.' },
  ],
})

const CODE = 'zQ7xK2mR9vL4'
const VIDEO_SRC = '/console/prefetch'

const input = ref('')
const phase = ref<'locked' | 'granted' | 'playing'>('locked')
const error = ref(false)
const attempts = ref(0)
const verifying = ref(false)
const clock = ref('--:--:--')

let timer: ReturnType<typeof setInterval> | null = null
let hideTimer: ReturnType<typeof setTimeout> | null = null

const bootLines = [
  '> establishing secure channel ........ OK',
  '> handshake: TLS-AES256-GCM-SHA384',
  '> node: phonewave-lab / console',
  '> protocol: ZQ-7',
  '> session: read-only · encrypted',
  '> status: UNAUTHORIZED',
]

const grantLines = [
  '> verifying authorization code ...... OK',
  '> signature valid',
  '> ACCESS GRANTED',
  '> welcome back, agent',
  '> decrypting payload ................. done',
]

onMounted(() => {
  const tick = () => {
    const d = new Date()
    const p = (n: number) => String(n).padStart(2, '0')
    clock.value = `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
  }
  tick()
  timer = setInterval(tick, 1000)
})
onUnmounted(() => {
  if (timer) clearInterval(timer)
  if (hideTimer) clearTimeout(hideTimer)
})

const submit = () => {
  if (verifying.value) return
  if (input.value.trim() === CODE) {
    verifying.value = true
    error.value = false
    setTimeout(() => {
      phase.value = 'granted'
      verifying.value = false
      hideTimer = setTimeout(() => { phase.value = 'playing' }, 1800)
    }, 650)
  } else {
    error.value = true
    attempts.value++
    input.value = ''
    if (hideTimer) clearTimeout(hideTimer)
    hideTimer = setTimeout(() => { error.value = false }, 650)
  }
}

const reset = () => {
  phase.value = 'locked'
  input.value = ''
  error.value = false
  attempts.value = 0
}
</script>

<template>
  <div class="term" :class="{ shake: error }">
    <div class="scanlines" aria-hidden="true" />
    <div class="noise" aria-hidden="true" />

    <!-- ===== LOCKED ===== -->
    <main v-if="phase === 'locked'" class="screen">
      <header class="topbar">
        <span class="dot r" /><span class="dot y" /><span class="dot g" />
        <span class="topbar-title">sys://phonewave-lab/console</span>
        <span class="topbar-clock">{{ clock }}</span>
      </header>

      <section class="lock-body">
        <div class="banner warn" :class="{ blink: error }">
          <span class="banner-glyph">!</span>
          <span v-if="!error">AUTHORIZATION REQUIRED</span>
          <span v-else>ACCESS DENIED — code rejected</span>
        </div>

        <pre class="bootlog">{{ bootLines.join('\n') }}</pre>

        <div class="attempts">
          attempts: <strong>{{ attempts }}</strong> · clearance level required: <strong>7</strong>
        </div>

        <form class="auth-form" @submit.prevent="submit">
          <label class="field-label" for="code">auth-code &gt;</label>
          <input
            id="code"
            v-model="input"
            class="field"
            type="password"
            autocomplete="off"
            spellcheck="false"
            :disabled="verifying"
            placeholder="enter authorization code"
          />
          <button class="btn" type="submit" :disabled="verifying || !input">
            <span v-if="!verifying">AUTHORIZE</span>
            <span v-else>VERIFYING…</span>
          </button>
        </form>

        <footer class="hint">
          // unauthorized access is logged and traced. proceed with caution.
        </footer>
      </section>
    </main>

    <!-- ===== GRANTED (transition) ===== -->
    <main v-else-if="phase === 'granted'" class="screen granted-screen">
      <div class="banner ok">
        <span class="banner-glyph">✓</span>
        <span>ACCESS GRANTED</span>
      </div>
      <pre class="bootlog ok-log">{{ grantLines.join('\n') }}</pre>
    </main>

    <!-- ===== PLAYING ===== -->
    <main v-else class="screen play-screen">
      <header class="topbar">
        <span class="dot r" /><span class="dot y" /><span class="dot g" />
        <span class="topbar-title">sys://phonewave-lab/console · payload</span>
        <span class="topbar-clock">{{ clock }}</span>
        <button class="lockback" type="button" @click="reset">LOCK</button>
      </header>

      <div class="player-wrap">
        <h2 class="player-title">老母猪排队跳进臭水沟</h2>
        <video
          :src="VIDEO_SRC"
          class="player"
          controls
          autoplay
          playsinline
          preload="metadata"
        >
          你的浏览器不支持视频播放。
        </video>
        <p class="player-meta">// payload decrypted · stream via ZQ-7 · session authorized</p>
      </div>
    </main>
  </div>
</template>

<style scoped>
.term {
  position: fixed;
  inset: 0;
  background: #070707;
  color: #c8c8c8;
  font-family: ui-monospace, 'Cascadia Code', 'SF Mono', Consolas, 'Courier New', monospace;
  overflow: auto;
}

/* CRT scanlines + noise */
.scanlines {
  position: fixed; inset: 0; z-index: 50; pointer-events: none;
  background: repeating-linear-gradient(
    to bottom,
    rgba(255, 255, 255, 0.025) 0,
    rgba(255, 255, 255, 0.025) 1px,
    transparent 1px,
    transparent 3px
  );
  mix-blend-mode: overlay;
}
.noise {
  position: fixed; inset: 0; z-index: 49; pointer-events: none; opacity: 0.04;
  background-image: radial-gradient(rgba(255,255,255,0.6) 1px, transparent 1px);
  background-size: 3px 3px;
}

.screen {
  position: relative;
  z-index: 2;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
}

/* top bar */
.topbar {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.6rem 1rem;
  border-bottom: 1px solid #1d1d1d;
  background: linear-gradient(180deg, #0e0e0e, #0a0a0a);
  font-size: 0.78rem;
  letter-spacing: 0.05em;
}
.dot { width: 0.7rem; height: 0.7rem; border-radius: 999px; display: inline-block; }
.dot.r { background: #ff5f56; }
.dot.y { background: #ffbd2e; }
.dot.g { background: #27c93f; }
.topbar-title { color: #6a6a6a; margin-left: 0.4rem; }
.topbar-clock { margin-left: auto; color: #5a5a5a; }
.lockback {
  margin-left: 1rem;
  background: transparent;
  border: 1px solid #3a3a3a;
  color: #8a8a8a;
  font-family: inherit;
  font-size: 0.7rem;
  letter-spacing: 0.1em;
  padding: 0.15rem 0.55rem;
  cursor: pointer;
  border-radius: 2px;
  transition: all 0.15s;
}
.lockback:hover { border-color: #ff3b30; color: #ff3b30; }

/* lock body */
.lock-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1.4rem;
  padding: 2rem 1.5rem;
}

.banner {
  display: inline-flex;
  align-items: center;
  gap: 0.75rem;
  font-size: clamp(1.1rem, 3.2vw, 1.9rem);
  font-weight: 700;
  letter-spacing: 0.16em;
  padding: 0.7rem 1.5rem;
  border: 1px solid;
  border-radius: 2px;
}
.banner .banner-glyph {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 1.5rem; height: 1.5rem;
  border: 1px solid currentColor;
  border-radius: 2px;
  font-size: 0.9rem;
}
.banner.warn {
  color: #ff3b30;
  border-color: rgba(255, 59, 48, 0.45);
  background: rgba(255, 59, 48, 0.06);
  text-shadow: 0 0 10px rgba(255, 59, 48, 0.5);
}
.banner.ok {
  color: #3ad07a;
  border-color: rgba(58, 208, 122, 0.45);
  background: rgba(58, 208, 122, 0.06);
  text-shadow: 0 0 10px rgba(58, 208, 122, 0.5);
}
.blink { animation: blink 0.18s steps(1) 4; }
@keyframes blink { 50% { opacity: 0.25; } }

.bootlog {
  margin: 0;
  font-size: 0.82rem;
  line-height: 1.7;
  color: #5fb36a;
  text-shadow: 0 0 6px rgba(95, 179, 106, 0.25);
  white-space: pre;
}
.ok-log { color: #3ad07a; }

.attempts {
  font-size: 0.78rem;
  color: #6a6a6a;
  letter-spacing: 0.04em;
}
.attempts strong { color: #b8b8b8; }

.auth-form {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  flex-wrap: wrap;
  justify-content: center;
  width: 100%;
  max-width: 34rem;
}
.field-label { color: #3ad07a; font-size: 0.95rem; }
.field {
  flex: 1;
  min-width: 12rem;
  background: transparent;
  border: none;
  border-bottom: 1px solid #333;
  color: #e8e8e8;
  font-family: inherit;
  font-size: 1rem;
  letter-spacing: 0.08em;
  padding: 0.5rem 0.3rem;
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
}
.field::placeholder { color: #444; letter-spacing: 0.04em; }
.field:focus {
  border-color: #ff3b30;
  box-shadow: 0 1px 0 0 #ff3b30, 0 0 12px rgba(255, 59, 48, 0.25);
}
.btn {
  font-family: inherit;
  font-size: 0.82rem;
  letter-spacing: 0.14em;
  padding: 0.6rem 1.4rem;
  background: transparent;
  color: #ff3b30;
  border: 1px solid #ff3b30;
  border-radius: 2px;
  cursor: pointer;
  transition: all 0.15s;
}
.btn:hover:not(:disabled) {
  background: #ff3b30;
  color: #0a0a0a;
  box-shadow: 0 0 16px rgba(255, 59, 48, 0.45);
}
.btn:disabled { opacity: 0.4; cursor: not-allowed; }

.hint {
  font-size: 0.7rem;
  color: #4a4a4a;
  letter-spacing: 0.03em;
  text-align: center;
}

/* shake on error */
.shake { animation: shake 0.32s cubic-bezier(.36,.07,.19,.97); }
@keyframes shake {
  10%, 90% { transform: translateX(-1px); }
  20%, 80% { transform: translateX(2px); }
  30%, 50%, 70% { transform: translateX(-4px); }
  40%, 60% { transform: translateX(4px); }
}

/* granted transition screen */
.granted-screen {
  align-items: center;
  justify-content: center;
  gap: 1.6rem;
  animation: fadeIn 0.3s ease;
}
@keyframes fadeIn { from { opacity: 0; } to { opacity: 1; } }

/* playing */
.play-screen { background: #000; }
.player-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.8rem;
  padding: 1.5rem 1rem 2.5rem;
}
.player {
  width: 100%;
  max-width: 1100px;
  max-height: 78dvh;
  background: #000;
  border: 1px solid #1a1a1a;
  border-radius: 2px;
  box-shadow: 0 0 40px rgba(0, 0, 0, 0.8);
}
.player-title {
  margin: 0;
  font-size: 0.95rem;
  font-weight: 600;
  color: #9a9a9a;
  letter-spacing: 0.02em;
}
.player-meta {
  font-size: 0.72rem;
  color: #4a4a4a;
  letter-spacing: 0.04em;
}

@media (max-width: 480px) {
  .banner { font-size: 1rem; letter-spacing: 0.1em; padding: 0.55rem 1rem; }
  .bootlog { font-size: 0.72rem; }
  .topbar-title { display: none; }
}
</style>
