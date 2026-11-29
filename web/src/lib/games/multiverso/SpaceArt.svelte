<script lang="ts">
	// A stand-in picture for a card whose painted art is not made yet. Gatos Espaciais get a
	// neon sky with a planet and a cat head in a glass helmet; Cães do Velho Oeste get a
	// desert sunset with a dog in a crooked hat. Every card has its own colors from its id.
	let { id, kind, collection = 'gatos' }: { id: string; kind: string; collection?: string } = $props();
	const seed = $derived([...id].reduce((h, ch) => (h * 31 + ch.charCodeAt(0)) % 360, 0));
	const west = $derived(collection === 'caes');
	const hue = $derived(west ? 18 + (seed % 24) : kind === 'action' ? 285 : kind === 'reaction' ? 45 : 270 + (seed % 60) - 30);
	const stars = $derived(Array.from({ length: 40 }, (_, i) => ({ x: (i * 53 + seed * 7) % 280, y: (i * 97 + seed * 3) % 392, r: 0.6 + ((i * 7) % 3) * 0.5 })));
	const px = $derived(70 + (seed % 140));
</script>

<svg viewBox="0 0 280 392" width="100%" height="100%" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
	<defs>
		<linearGradient id="sky-{id}" x1="0" y1="0" x2="0" y2="1">
			{#if west}
				<stop offset="0" stop-color="hsl({hue + 330} 60% 22%)" />
				<stop offset="0.55" stop-color="hsl({hue} 90% 52%)" />
				<stop offset="1" stop-color="hsl({hue + 20} 80% 30%)" />
			{:else}
				<stop offset="0" stop-color="hsl({hue} 70% 14%)" />
				<stop offset="0.6" stop-color="hsl({hue + 25} 65% 26%)" />
				<stop offset="1" stop-color="hsl({hue - 20} 60% 12%)" />
			{/if}
		</linearGradient>
		<radialGradient id="pl-{id}" cx="0.35" cy="0.3">
			<stop offset="0" stop-color="hsl({hue + 150} 90% 70%)" />
			<stop offset="1" stop-color="hsl({hue + 190} 70% 28%)" />
		</radialGradient>
	</defs>
	<rect width="280" height="392" fill="url(#sky-{id})" />

	{#if west}
		<circle cx={px} cy="150" r="58" fill="#ffe29a" opacity="0.92" />
		<circle cx={px} cy="150" r="82" fill="#ffd36e" opacity="0.18" />
		<path d="M0 250 L40 215 L70 215 L96 250Z M170 250 L196 200 L240 200 L262 250Z" fill="hsl({hue + 350} 55% 22%)" />
		<path d="M0 392 V275 Q90 250 160 272 T280 262 V392Z" fill="hsl({hue + 345} 50% 17%)" />
		<g fill="hsl({hue + 140} 40% 20%)"><rect x="232" y="228" width="9" height="44" rx="4" /><rect x="222" y="244" width="7" height="18" rx="3" /><rect x="244" y="238" width="7" height="16" rx="3" /></g>
	{:else}
		{#each stars as s}<circle cx={s.x} cy={s.y} r={s.r} fill="#fff" opacity="0.8" />{/each}
		<circle cx={px} cy="100" r="46" fill="url(#pl-{id})" opacity="0.9" />
		<ellipse cx={px} cy="102" rx="76" ry="10" fill="none" stroke="#3fe6ff" stroke-width="2.5" opacity="0.7" transform="rotate(-14 {px} 102)" />
		<path d="M0 300 Q70 270 140 295 T280 280 V392 H0Z" fill="hsl({hue} 60% 10%)" opacity="0.85" />
	{/if}

	{#if kind === 'creature' && west}
		<g transform="translate(140 196)">
			<ellipse rx="52" ry="48" fill="#c98a4a" />
			<path d="M-46 -8 Q-70 30 -50 56 Q-36 30 -34 6Z M46 -8 Q70 30 50 56 Q36 30 34 6Z" fill="#8a5a2e" />
			<ellipse cx="-17" cy="-4" rx="7" ry="9" fill="#10101c" /><ellipse cx="17" cy="-4" rx="7" ry="9" fill="#10101c" />
			<circle cx="-15" cy="-7" r="2.4" fill="#fff" /><circle cx="19" cy="-7" r="2.4" fill="#fff" />
			<ellipse cx="0" cy="18" rx="22" ry="16" fill="#e8c898" /><ellipse cx="0" cy="10" rx="8" ry="6" fill="#1a1010" />
			<path d="M-64 -30 Q-10 -48 -4 -74 Q4 -50 64 -30 Q10 -22 -64 -30Z" fill="#5a3418" transform="rotate(-8)" />
			<rect x="-34" y="-52" width="68" height="16" rx="6" fill="#6a4020" transform="rotate(-8)" />
			<path d="M-40 52 Q0 72 40 52 L30 78 H-30Z" fill="#c8302a" />
		</g>
	{:else if kind === 'creature'}
		<g transform="translate(140 190)">
			<circle r="62" fill="#9fe9ff22" stroke="#bff6ff" stroke-width="3" />
			<path d="M-38 -24 L-44 -60 L-14 -40Z M38 -24 L44 -60 L14 -40Z" fill="#e8a24a" />
			<ellipse rx="40" ry="34" fill="#f0b45a" />
			<ellipse cx="-14" cy="-4" rx="7" ry="9" fill="#10101c" />
			<ellipse cx="14" cy="-4" rx="7" ry="9" fill="#10101c" />
			<circle cx="-12" cy="-7" r="2.4" fill="#fff" />
			<circle cx="16" cy="-7" r="2.4" fill="#fff" />
			<path d="M-5 10 L5 10 L0 16Z" fill="#c96a7a" />
			<path d="M-24 12 H-48 M-24 18 L-46 26 M24 12 H48 M24 18 L46 26" stroke="#fff" stroke-width="1.5" opacity="0.7" />
			<path d="M-42 -30 Q0 -80 42 -30" fill="none" stroke="#fff" stroke-width="3" opacity="0.5" />
		</g>
	{:else if kind === 'action'}
		<g transform="translate(140 190)" stroke-linecap="round">
			<path d="M0 -90 L24 -20 L90 0 L24 20 L0 90 L-24 20 L-90 0 L-24 -20Z" fill="hsl({hue + 20} 90% 65%)" opacity="0.9" />
			<path d="M0 -90 V90 M-90 0 H90" stroke="#fff" stroke-width="3" opacity="0.7" />
		</g>
	{:else}
		<g transform="translate(140 190)">
			<path d="M-80 70 A80 80 0 0 1 80 70Z" fill="#ffd24a22" stroke="#ffd24a" stroke-width="3.5" />
			<path d="M-56 70 A56 56 0 0 1 56 70" fill="none" stroke="#fff" stroke-width="2" opacity="0.6" stroke-dasharray="6 7" />
		</g>
	{/if}
</svg>
