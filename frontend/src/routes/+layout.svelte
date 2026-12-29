<script lang="ts">
	import { Toaster } from '#lib/components/ui/sonner/index.ts';

	import '../app.css';

	let { children } = $props();
</script>

<Toaster />
{@render children()}
