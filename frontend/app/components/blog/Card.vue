<script setup lang="ts">
const props = defineProps<{ post: Post; variant?: 'default' | 'hero' }>()
const isHero = computed(() => props.variant === 'hero')
const hasCover = computed(() => !!props.post.cover)
const initial = computed(() => (props.post.title || '').trim().charAt(0).toUpperCase() || '#')
const meta = computed(() => {
  const p = props.post
  return [p.publishedAt ? formatDate(p.publishedAt) : '', p.views ? `${p.views} 阅读` : ''].filter(Boolean)
})
</script>

<template>
  <article class="bc" :class="{ hero: isHero }">
    <NuxtLink :to="`/blog/${post.slug}`" class="inner">
      <div class="cover">
        <img v-if="hasCover" :src="post.cover" :alt="post.title" loading="lazy" />
        <div v-else class="fallback">
          <span class="fb-cat">{{ post.category?.name || 'BLOG' }}</span>
          <span class="fb-initial">{{ initial }}</span>
        </div>
        <span v-if="post.isTop" class="pin">★ PINNED</span>
      </div>

      <div class="body">
        <div v-if="post.category || post.tags?.length" class="chips">
          <span v-if="post.category" class="chip cat">{{ post.category.name }}</span>
          <span v-for="t in post.tags" :key="t.id" class="chip">#{{ t.name }}</span>
        </div>

        <component :is="isHero ? 'h2' : 'h3'" class="title" :class="{ 'hero-title': isHero }">
          {{ post.title }}
        </component>

        <p v-if="post.summary" class="summary">{{ post.summary }}</p>

        <div class="meta font-term">
          <template v-for="(m, i) in meta" :key="i">
            <span>{{ m }}</span>
            <span v-if="i < meta.length - 1" class="dot">·</span>
          </template>
          <span class="read">→</span>
        </div>
      </div>
    </NuxtLink>
  </article>
</template>

<style scoped>
.bc {
  --bc-line: var(--term-line);
  --bc-gold: var(--term-gold);
  position: relative;
  height: 100%;
}
.inner {
  display: flex;
  flex-direction: column;
  height: 100%;
  text-decoration: none;
  background: var(--term-glass);
  border: 1px solid var(--bc-line);
  border-radius: 6px;
  overflow: hidden;
  transition: transform 0.18s ease, border-color 0.18s ease, box-shadow 0.18s ease;
}
.bc:hover .inner {
  transform: translateY(-3px);
  border-color: var(--bc-gold);
  box-shadow: 0 8px 28px rgba(217, 144, 23, 0.22);
}

.cover {
  position: relative;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: linear-gradient(135deg, #f5e7c4, #e6cf9f);
}
.cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.4s ease;
}
.bc:hover .cover img { transform: scale(1.05); }

.fallback {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.25rem;
  background:
    repeating-linear-gradient(45deg, rgba(217,144,23,0.06) 0 12px, transparent 12px 24px),
    linear-gradient(135deg, #fbf3df, #ecd6a8);
}
.fb-cat {
  font-family: var(--term-font);
  font-size: 0.62rem;
  letter-spacing: 0.22em;
  color: var(--term-brown-soft);
}
.fb-initial {
  font-family: var(--term-display);
  font-size: 3.2rem;
  line-height: 1;
  color: var(--term-gold);
  text-shadow: 0 2px 0 rgba(95, 61, 26, 0.18);
}

.pin {
  position: absolute;
  top: 0.55rem;
  left: 0.55rem;
  z-index: 2;
  font-family: var(--term-font);
  font-size: 0.6rem;
  letter-spacing: 0.15em;
  color: #fff;
  background: var(--term-red);
  padding: 0.18rem 0.5rem;
  border-radius: 3px;
  box-shadow: 0 2px 8px rgba(192, 57, 43, 0.35);
}

.body {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  padding: 1rem 1.1rem 1.1rem;
  flex: 1;
}
.chips { display: flex; flex-wrap: wrap; gap: 0.4rem; }
.chip {
  font-family: var(--term-font);
  font-size: 0.62rem;
  letter-spacing: 0.08em;
  padding: 0.12rem 0.5rem;
  border-radius: 3px;
  border: 1px solid var(--bc-line);
  color: var(--term-brown);
  background: rgba(240, 180, 41, 0.08);
}
.chip.cat { color: var(--term-red); border-color: rgba(192, 57, 43, 0.3); background: rgba(192, 57, 43, 0.06); }

.title {
  font-size: 1.15rem;
  font-weight: 700;
  line-height: 1.35;
  color: var(--ui-text-highlighted);
  transition: color 0.18s ease;
}
.bc:hover .title { color: var(--bc-gold); }

.summary {
  font-size: 0.86rem;
  line-height: 1.6;
  color: var(--ui-text-muted);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.meta {
  margin-top: auto;
  display: flex;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.7rem;
  color: var(--term-brown-soft);
}
.meta .dot { opacity: 0.6; }
.meta .read {
  margin-left: auto;
  color: var(--term-gold);
  transition: transform 0.18s ease;
}
.bc:hover .meta .read { transform: translateX(3px); }

/* hero variant */
.bc.hero .inner { flex-direction: row; }
.bc.hero .cover {
  aspect-ratio: auto;
  width: 42%;
  flex-shrink: 0;
}
.bc.hero .body {
  justify-content: center;
  padding: 1.6rem 1.8rem;
  gap: 0.8rem;
}
.hero-title {
  font-size: 1.7rem;
  font-weight: 800;
  line-height: 1.25;
}
.bc.hero .summary { -webkit-line-clamp: 3; line-clamp: 3; font-size: 0.92rem; }

@media (max-width: 640px) {
  .bc.hero .inner { flex-direction: column; }
  .bc.hero .cover { width: 100%; aspect-ratio: 16 / 9; }
  .hero-title { font-size: 1.4rem; }
}
</style>
