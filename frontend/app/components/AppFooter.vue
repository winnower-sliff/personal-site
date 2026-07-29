<script setup lang="ts">
const year = new Date().getFullYear()
</script>

<template>
  <footer class="border-t border-default py-6 text-sm text-muted">
    <UContainer class="text-center">
      &copy; {{ year }} Personal Site. Built with Nuxt &amp; Go.
    </UContainer>
  </footer>
</template>
