package storing

import (
	"context"
	"io"
	"path/filepath"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/storage"
	storagehttp "github.com/alexchangmy/anvil/storage/http"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin store-and-open
func StoreAndCopy(ctx context.Context, disk *storage.Disk, input io.Reader, destination io.Writer) error {
	key, err := storage.ParseKey("reports/annual.pdf")
	if err != nil {
		return err
	}
	if _, err := disk.Put(ctx, key, input, storage.PutOptions{ContentType: "application/pdf", Condition: storage.IfAbsent()}); err != nil {
		return err
	}
	body, _, err := disk.Open(ctx, key, storage.ReadOptions{})
	if err != nil {
		return err
	}
	defer body.Close()
	_, err = io.Copy(destination, body)
	return err
}

// doc-example:end store-and-open

// doc-example:begin save-local-file
// LocalVideo saves an object for a program that reads files, such as ffmpeg.
func LocalVideo(ctx context.Context, disk *storage.Disk, key storage.ObjectKey, folder string) (string, error) {
	path := filepath.Join(folder, "intro.mp4")
	_, err := disk.SaveFile(ctx, key, path, storage.ReadOptions{})
	return path, err
}

// doc-example:end save-local-file

// doc-example:begin deferred-storage-errors
func AuthorizedStream(disk *storage.Disk, key storage.ObjectKey, authorize func(context.Context) error) anvilhttp.Stream {
	return anvilhttp.StreamFrom(func(ctx context.Context) (anvilhttp.StreamContent, error) {
		if err := authorize(ctx); err != nil {
			return anvilhttp.StreamContent{}, err
		}
		body, info, err := disk.Open(ctx, key, storage.ReadOptions{})
		if err != nil {
			return anvilhttp.StreamContent{}, storagehttp.ResponseError(err)
		}
		return anvilhttp.StreamContent{Body: body, MediaType: anvilhttp.MediaType(info.Object.ContentType), Length: value.Set(info.Length)}, nil
	}).WithDisposition(anvilhttp.DispositionAttachment)
}

// doc-example:end deferred-storage-errors
