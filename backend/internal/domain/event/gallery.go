package event

// MaxGalleryStorageBytes is the initial storage limit (500 MiB).
// When validating storage, other packages should use Event.MaxStorageBytes
// loaded from the database instead.
const MaxGalleryStorageBytes int64 = 500 * 1024 * 1024

type GalleryStats struct {
	Count     int
	UsedBytes int64
}
