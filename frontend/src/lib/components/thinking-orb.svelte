<script lang="ts">
	import { prefersReducedMotion, Tween } from 'svelte/motion';
	import { MODE_FRAMES, paintFrame, resolvePreset } from 'thinking-orbs/engine';

	let { paused }: { paused: boolean } = $props();

	// A paused orb slows down until it stops, and keeps that pose
	const pace = Tween.of(() => (paused ? 0 : 1), { duration: 900 });
	const moving = $derived(pace.current > 0);
	let seconds = 0.6;

	// The package tunes its orbs for this size beside text
	const size = 20;
	const { mode, speed, opts } = resolvePreset('searching', size);

	// Only the engine of the package is used, since its own component needs React
	function animate(canvas: HTMLCanvasElement) {
		const scale = devicePixelRatio;
		canvas.width = canvas.height = size * scale;
		const context = canvas.getContext('2d')!;
		context.scale(scale, scale);

		function draw() {
			const dark = document.documentElement.classList.contains('dark');
			context.clearRect(0, 0, size, size);
			paintFrame(context, MODE_FRAMES[mode](size, seconds, opts), dark);
		}

		// People who prefer less motion only see this first picture
		draw();
		if (!moving || prefersReducedMotion.current) return;

		let last = performance.now();
		let request = requestAnimationFrame(function next(now) {
			seconds += ((now - last) / 1000) * speed * pace.current;
			last = now;
			draw();
			request = requestAnimationFrame(next);
		});
		return () => cancelAnimationFrame(request);
	}
</script>

<canvas {@attach animate} aria-hidden="true" class="size-5"></canvas>
