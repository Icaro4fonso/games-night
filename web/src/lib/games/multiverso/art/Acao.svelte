<script lang="ts">
	let { size = 80 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 80 80" width={size} height={size} role="img" aria-label="Uma carta de ação, com uma faísca de magia">
	<rect width="80" height="80" rx="8" fill="#0f1830" />
	<rect x="20" y="8" width="40" height="64" rx="5" fill="#3a2a6a" stroke="#b98aff" stroke-width="2.5" />
	<path d="M40 16l5 14 14 2-11 9 4 14-12-8-12 8 4-14-11-9 14-2Z" fill="#ffe08a" stroke="#fff" stroke-width="1" stroke-linejoin="round" />
	<rect x="26" y="58" width="28" height="6" rx="2" fill="#141018" />
</svg>
