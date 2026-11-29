<script lang="ts">
	let { size = 80 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 80 80" width={size} height={size} role="img" aria-label="Uma carta de criatura, com um monstro e os números de ataque e vida">
	<rect width="80" height="80" rx="8" fill="#0f1830" />
	<rect x="20" y="8" width="40" height="64" rx="5" fill="#4a5a72" stroke="#d9b25c" stroke-width="2.5" />
	<rect x="24" y="14" width="32" height="26" rx="3" fill="#1f3a6a" />
	<path d="M30 38l5-14 5 8 5-10 4 16Z" fill="#ffb347" />
	<circle cx="52" cy="14" r="5" fill="#ffd36e" />
	<rect x="24" y="46" width="32" height="10" rx="2" fill="#141018" />
	<circle cx="30" cy="64" r="5" fill="#ffd36e" /><circle cx="50" cy="64" r="5" fill="#ff6b6b" />
</svg>
