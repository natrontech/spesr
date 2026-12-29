<script lang="ts">
	const emojis = Array.from({ length: 24 }, () => ({
		left: `${Math.random() * 90}%`,
		size: `${1.25 + Math.random() * 1.5}rem`
	}));
</script>

<div aria-hidden="true" class="pointer-events-none absolute inset-0 overflow-hidden">
	{#each emojis as { left, size }, index (index)}
		<!-- The first one falls right away, and the others wait out of sight above the sheet -->
		<span
			class="absolute bottom-full whitespace-nowrap"
			style:left
			style:font-size={size}
			style:animation-delay="{index * 0.05}s"
		>
			⁶🤷‍♂️⁷
		</span>
	{/each}
</div>

<style>
	/* The fall ends below the sheet, so nothing is left to see afterwards or with reduced motion */
	span {
		animation:
			fall 2.5s linear both,
			seesaw 0.3s ease-in-out infinite alternate;
	}

	/* Starts a bit higher, so a tilted corner doesn't show before the fall */
	@keyframes fall {
		from {
			translate: 0 -50%;
		}
		to {
			translate: 0 120vh;
		}
	}

	@keyframes seesaw {
		from {
			rotate: -25deg;
		}
		to {
			rotate: 25deg;
		}
	}
</style>
