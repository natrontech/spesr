// Long enough to read small print, and small enough for a slow mobile connection
const maxEdge = 2400;

// Returns the receipt as the backend takes it: a PDF as it is, and any image the browser can show as an upright JPEG
export async function prepareReceipt(file: File): Promise<Blob> {
	if (file.type === 'application/pdf') return file;

	// An image element applies the photo's rotation, and Safari shows HEIC photos in one
	const url = URL.createObjectURL(file);
	try {
		const image = new Image();
		image.src = url;
		await image.decode();

		const scale = Math.min(1, maxEdge / Math.max(image.naturalWidth, image.naturalHeight));
		const canvas = document.createElement('canvas');
		canvas.width = Math.round(image.naturalWidth * scale);
		canvas.height = Math.round(image.naturalHeight * scale);
		const context = canvas.getContext('2d')!;
		// JPEG has no transparency, which would turn black
		context.fillStyle = 'white';
		context.fillRect(0, 0, canvas.width, canvas.height);
		context.drawImage(image, 0, 0, canvas.width, canvas.height);

		return await new Promise((resolve, reject) =>
			canvas.toBlob(
				(blob) => (blob ? resolve(blob) : reject(new Error('The image is too large'))),
				'image/jpeg',
				0.85
			)
		);
	} finally {
		URL.revokeObjectURL(url);
	}
}
