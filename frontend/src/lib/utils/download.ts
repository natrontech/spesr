export function download(blob: Blob, filename: string) {
	const url = URL.createObjectURL(blob);
	const link = document.createElement('a');
	link.href = url;
	link.download = filename;
	link.click();
	// Safari starts the download only after this task, so the address has to outlive it
	setTimeout(() => URL.revokeObjectURL(url), 60_000);
}
