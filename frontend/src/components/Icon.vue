<script setup lang="ts">
const paths = {
  brand: 'M4 8a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v11H4V8Z M4 16l4-4 4 4 3-3 5 5 M15.5 10h.01',
  cloud: 'M6 18a4.5 4.5 0 0 1-.6-9A6.5 6.5 0 0 1 18 10a4 4 0 0 1 0 8H6Z',
  settings: 'M10 2h4l.7 3 2.7 1.5 2.9-.9 2 3.5-2.2 2.1v3l2.2 2.1-2 3.5-2.9-.9-2.7 1.5-.7 3h-4l-.7-3-2.7-1.5-2.9.9-2-3.5 2.2-2.1v-3L1.7 9.1l2-3.5 2.9.9L9.3 5l.7-3Z M15 12.5a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z',
  upload: 'M12 16V3m-5 5 5-5 5 5M4 16v4a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-4',
  clipboard: 'M9 5H6a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-3 M9 3h6v5H9z M8 14h8 M8 18h5',
  search: 'M21 21l-4.4-4.4m2.4-5.1a7.5 7.5 0 1 1-15 0 7.5 7.5 0 0 1 15 0Z',
  zoom: 'M21 21l-4.4-4.4m2.4-5.1a7.5 7.5 0 1 1-15 0 7.5 7.5 0 0 1 15 0ZM8 11.5h7m-3.5-3.5v7',
  refresh: 'M20 11a8 8 0 0 0-14-5L3 9m0-5v5h5m-4 4a8 8 0 0 0 14 5l3-3m0 5v-5h-5',
  trash: 'M3 6h18M9 6V3h6v3M6 6l1 14h10l1-14M10 10v6m4-6v6',
  image: 'M3 5h18v14H3z M3 16l5-5 5 5 3-3 5 5 M16 9h.01',
  file: 'M6 3h8l4 4v14H6z M14 3v5h4 M9 13h6 M9 17h6',
  copy: 'M8 8h12v12H8z M16 4H4v12',
  left: 'M15 18l-6-6 6-6',
  right: 'M9 18l6-6-6-6',
  close: 'M6 6l12 12M18 6 6 18',
  check: 'M5 12l4 4L19 6',
  alert: 'M12 8v5m0 3h.01M3 20l9-17 9 17H3z',
}
defineProps<{ name: keyof typeof paths; size?: number }>()
</script>

<template>
  <svg :width="size ?? 18" :height="size ?? 18" viewBox="0 0 24 24" fill="none"
    stroke="currentColor" stroke-width="1.65" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true">
    <path :d="paths[name]" />
  </svg>
</template>
