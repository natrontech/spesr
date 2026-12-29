<script lang="ts">
	let { children } = $props();
</script>

<main class="mx-auto flex min-h-dvh w-full max-w-sm flex-col items-center justify-center p-6">
	{@render children()}
</main>
