<script lang="ts">
	let { size = 80 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 80 80" width={size} height={size} role="img" aria-label="Uma carta virada para baixo, uma reação">
	<rect width="80" height="80" rx="8" fill="#0f1830" />
	<rect x="20" y="8" width="40" height="64" rx="5" fill="#10303a" stroke="#6ad7c8" stroke-width="2.5" />
	<path d="M24 14L56 66M56 14L24 66" stroke="#6ad7c855" stroke-width="3" />
	<circle cx="40" cy="40" r="11" fill="#141018" stroke="#6ad7c8" stroke-width="2" />
	<text x="40" y="46" text-anchor="middle" font-family="Bebas Neue, Impact, sans-serif" font-size="18" fill="#bff5ff">?</text>
</svg>
