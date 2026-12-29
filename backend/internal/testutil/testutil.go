// Package testutil makes the files tests use as receipts
package testutil

import (
	"bytes"
	"image"
	"image/jpeg"
	"io"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/stretchr/testify/require"
)

// JPEG returns a small photo
func JPEG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 60, 90)), nil))
	return buf.Bytes()
}

// PDF returns a document with the given number of pages
func PDF(t *testing.T, pages int) []byte {
	t.Helper()
	conf, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	require.NoError(t, err)
	images := make([]io.Reader, pages)
	for i := range images {
		images[i] = bytes.NewReader(JPEG(t))
	}
	var buf bytes.Buffer
	require.NoError(t, api.ImportImages(t.Context(), nil, &buf, images, nil, conf))
	return buf.Bytes()
}
