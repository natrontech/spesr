import { toast } from 'svelte-sonner';

export const showError = (message: string, error: unknown) => {
	toast.error(message, {
		description: error instanceof Error ? error.message : undefined,
		duration: 10000
	});
};
