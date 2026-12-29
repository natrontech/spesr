<script lang="ts">
	import { Toaster } from '#lib/components/ui/sonner/index.ts';
	import { getLocale } from '#lib/paraglide/runtime.js';

	import '../app.css';

	let { children } = $props();

	document.documentElement.lang = getLocale();
</script>

<Toaster />
{@render children()}
