import { tick } from 'svelte';

// Moves everything with a view-transition-name from one layout to the next instead of jumping between them
export async function morph(update: () => void) {
	// Older browsers change the layout without a transition
	if (!document.startViewTransition) return update();
	const transition = document.startViewTransition(() => {
		update();
		return tick();
	});
	// The browser skips the animation in a hidden tab or for a newer one, but still changes the layout
	transition.ready.catch(() => {});
	await transition.updateCallbackDone;
}
